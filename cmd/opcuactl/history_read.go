// SPDX-License-Identifier: MIT

package opcuactl

import (
	"context"
	"time"

	"github.com/otfabric/go-opcua"
	"github.com/otfabric/go-opcua/ua"
	"github.com/spf13/cobra"
)

// historyItem is a value of a history read, and how it was modified.
type historyItem struct {
	value *ua.DataValue
	info  *ua.ModificationInfo
}

// readHistory reads the values of a node with details: it follows
// continuation points, up to limit values (0 = all). A Good or Uncertain
// result without data (GoodNoData) is no error.
func readHistory(ctx context.Context, c *opcua.Client, nodeID *ua.NodeID, details any, limit uint32) ([]historyItem, error) {
	var out []historyItem
	node := &ua.HistoryReadValueID{NodeID: nodeID}
	for {
		var resp *ua.HistoryReadResponse
		var err error
		nodes := []*ua.HistoryReadValueID{node}
		switch d := details.(type) {
		case *ua.ReadRawModifiedDetails:
			resp, err = c.HistoryReadRawModified(ctx, nodes, d)
		case *ua.ReadProcessedDetails:
			resp, err = c.HistoryReadProcessed(ctx, nodes, d)
		case *ua.ReadAtTimeDetails:
			resp, err = c.HistoryReadAtTime(ctx, nodes, d)
		}
		if err != nil {
			return nil, err
		}
		items, next, err := historyPage(resp)
		if err != nil {
			return nil, err
		}
		out = append(out, items...)
		if limit > 0 && uint32(len(out)) >= limit {
			if len(next) > 0 {
				_, _ = c.HistoryReleaseContinuationPoints(ctx, details, &ua.HistoryReadValueID{NodeID: nodeID, ContinuationPoint: next})
			}
			return out[:limit], nil
		}
		if len(next) == 0 {
			return out, nil
		}
		node = &ua.HistoryReadValueID{NodeID: nodeID, ContinuationPoint: next}
	}
}

// historyPage returns the values of a HistoryRead response of one node and
// its continuation point, or the status of a result that is Bad (an unknown
// node, a node without history, a mode the server does not support).
func historyPage(resp *ua.HistoryReadResponse) ([]historyItem, []byte, error) {
	if resp == nil || len(resp.Results) == 0 || resp.Results[0] == nil {
		return nil, nil, ua.StatusBadUnknownResponse
	}
	r := resp.Results[0]
	if isBadStatus(r.StatusCode) {
		return nil, nil, r.StatusCode
	}
	if r.HistoryData == nil {
		return nil, r.ContinuationPoint, nil
	}
	var values []*ua.DataValue
	var infos []*ua.ModificationInfo
	switch hd := r.HistoryData.Value.(type) {
	case *ua.HistoryData:
		values = hd.DataValues
	case *ua.HistoryModifiedData:
		values, infos = hd.DataValues, hd.ModificationInfos
	}
	var out []historyItem
	for i, v := range values {
		if v == nil {
			continue
		}
		item := historyItem{value: v}
		if i < len(infos) {
			item.info = infos[i]
		}
		out = append(out, item)
	}
	return out, r.ContinuationPoint, nil
}

// aggregateFlags configure the calculation of aggregates (Part 13
// §4.2.1.2). Without any the
// configuration of the node or the server applies.
type aggregateFlags struct {
	cmd                 *cobra.Command
	uncertainAsBad      bool
	percentBad          uint8
	percentGood         uint8
	slopedExtrapolation bool
}

func (f *aggregateFlags) register(cmd *cobra.Command) {
	f.cmd = cmd
	cmd.Flags().BoolVar(&f.uncertainAsBad, "treat-uncertain-as-bad", true, "Processed mode: Uncertain values count as Bad")
	cmd.Flags().Uint8Var(&f.percentBad, "percent-data-bad", 100, "Processed mode: percentage of Bad data that makes a result Bad")
	cmd.Flags().Uint8Var(&f.percentGood, "percent-data-good", 100, "Processed mode: percentage of Good data that makes a result Good")
	cmd.Flags().BoolVar(&f.slopedExtrapolation, "sloped-extrapolation", false, "Processed mode: extrapolate with the slope of the last values instead of the last value")
}

// config returns the configuration. Without any flag it says to use that of
// the server: an unset structure is an override with every field 0.
func (f *aggregateFlags) config() (*ua.AggregateConfiguration, error) {
	fl := f.cmd.Flags()
	if !fl.Changed("treat-uncertain-as-bad") && !fl.Changed("percent-data-bad") && !fl.Changed("percent-data-good") && !fl.Changed("sloped-extrapolation") {
		return &ua.AggregateConfiguration{UseServerCapabilitiesDefaults: true}, nil
	}
	if f.percentBad > 100 || f.percentGood > 100 || int(f.percentBad)+int(f.percentGood) < 100 {
		return nil, exitCodef(exitUsage, "--percent-data-bad and --percent-data-good are percentages, together 100 or more")
	}
	return &ua.AggregateConfiguration{
		TreatUncertainAsBad: f.uncertainAsBad, PercentDataBad: f.percentBad, PercentDataGood: f.percentGood,
		UseSlopedExtrapolation: f.slopedExtrapolation,
	}, nil
}

// processedDetails reads an aggregate.
func (f *aggregateFlags) processedDetails(start, end time.Time, interval time.Duration, aggregate string) (*ua.ReadProcessedDetails, error) {
	if interval == 0 {
		return nil, exitCodef(exitUsage, "--interval is required for processed mode")
	}
	aggID, err := aggregateNodeID(aggregate)
	if err != nil {
		return nil, exitCode(exitUsage, err)
	}
	cfg, err := f.config()
	if err != nil {
		return nil, err
	}
	return &ua.ReadProcessedDetails{
		StartTime: start, EndTime: end, ProcessingInterval: float64(interval / time.Millisecond),
		AggregateType: []*ua.NodeID{aggID}, AggregateConfiguration: cfg,
	}, nil
}
