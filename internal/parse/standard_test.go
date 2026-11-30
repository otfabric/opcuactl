// SPDX-License-Identifier: MIT

package parse

import "testing"

func TestStandardNodeID(t *testing.T) {
	for in, want := range map[string]string{"Organizes": "i=35", "ns=2;s=x": "ns=2;s=x", "HasComponent": "i=47", "i=61": "i=61", "Double": "i=11"} {
		if n, err := StandardNodeID(in); err != nil || n.String() != want {
			t.Errorf("%s = %v, %v, want %s", in, n, err, want)
		}
	}
	for _, in := range []string{"", "NoSuchThing", "x=1"} {
		if n, err := StandardNodeID(in); err == nil {
			t.Errorf("%q = %v", in, n)
		}
	}
}
