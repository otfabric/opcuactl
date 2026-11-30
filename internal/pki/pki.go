// SPDX-License-Identifier: MIT

// Package pki reads certificates, CRLs and trust lists from files.
package pki

import (
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/go-opcua/uapolicy"
)

// ReadFile reads the certificates and CRLs of a PEM file (any number
// of CERTIFICATE and X509 CRL blocks) or of a DER file (a certificate, a
// chain of certificates or a CRL).
func ReadFile(file string) (certs, crls [][]byte, err error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, nil, err
	}
	rest := b
	found := false
	for {
		var block *pem.Block
		block, rest = pem.Decode(rest)
		if block == nil {
			break
		}
		found = true
		switch block.Type {
		case "CERTIFICATE":
			if _, err := uapolicy.ParseCertificate(block.Bytes); err != nil {
				return nil, nil, fmt.Errorf("%s: %w", file, err)
			}
			certs = append(certs, block.Bytes)
		case "X509 CRL":
			if _, err := x509.ParseRevocationList(block.Bytes); err != nil {
				return nil, nil, fmt.Errorf("%s: %w", file, err)
			}
			crls = append(crls, block.Bytes)
		}
	}
	if found {
		if len(certs)+len(crls) == 0 {
			return nil, nil, fmt.Errorf("%s: not a certificate or CRL (no CERTIFICATE or X509 CRL PEM block)", file)
		}
		return certs, crls, nil
	}
	if cs, err := uapolicy.ParseCertificates(b); err == nil && len(cs) > 0 {
		for _, c := range cs {
			certs = append(certs, c.Raw)
		}
		return certs, nil, nil
	}
	if _, err := x509.ParseRevocationList(b); err == nil {
		return nil, [][]byte{b}, nil
	}
	return nil, nil, fmt.Errorf("%s: not a certificate or CRL (PEM or DER)", file)
}

// The directories of a trust list in the PKI layout of OPC UA applications
// (UA-.NETStandard, open62541): trusted/certs, trusted/crl, issuer/certs,
// issuer/crl.
var Dirs = []struct {
	List string
	Dir  string
	Mask ua.TrustListMasks
}{
	{"trusted", filepath.Join("trusted", "certs"), ua.TrustListMasksTrustedCertificates},
	{"trusted-crl", filepath.Join("trusted", "crl"), ua.TrustListMasksTrustedCrls},
	{"issuer", filepath.Join("issuer", "certs"), ua.TrustListMasksIssuerCertificates},
	{"issuer-crl", filepath.Join("issuer", "crl"), ua.TrustListMasksIssuerCrls},
}

// Lists returns the four lists of a trust list in the order of
// Dirs.
func Lists(tl *ua.TrustListDataType) [4]*[][]byte {
	return [4]*[][]byte{&tl.TrustedCertificates, &tl.TrustedCrls, &tl.IssuerCertificates, &tl.IssuerCrls}
}

// ReadDir reads a directory in the layout of Dirs into tl and returns
// the lists it found.
func ReadDir(dir string, tl *ua.TrustListDataType) (ua.TrustListMasks, error) {
	var found ua.TrustListMasks
	lists := Lists(tl)
	for i, d := range Dirs {
		files, err := os.ReadDir(filepath.Join(dir, d.Dir))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return 0, err
		}
		found |= d.Mask
		for _, f := range files {
			if f.IsDir() || strings.HasPrefix(f.Name(), ".") {
				continue
			}
			certs, crls, err := ReadFile(filepath.Join(dir, d.Dir, f.Name()))
			if err != nil {
				return 0, err
			}
			switch crl := strings.HasSuffix(d.List, "-crl"); {
			case crl && len(certs) > 0:
				return 0, fmt.Errorf("%s: a certificate in %s", filepath.Join(dir, d.Dir, f.Name()), d.Dir)
			case !crl && len(crls) > 0:
				return 0, fmt.Errorf("%s: a CRL in %s", filepath.Join(dir, d.Dir, f.Name()), d.Dir)
			}
			*lists[i] = append(*lists[i], certs...)
			*lists[i] = append(*lists[i], crls...)
		}
	}
	if found == 0 {
		return 0, fmt.Errorf("%s: no trusted/certs, trusted/crl, issuer/certs or issuer/crl directory", dir)
	}
	return found, nil
}
