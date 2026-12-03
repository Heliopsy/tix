// SPDX-License-Identifier: AGPL-3.0-or-later

package selfupdate

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/asn1"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// The release workflow's keyless signing identity. GoReleaser signs
// checksums.txt with `cosign sign-blob --bundle`, under the GitHub Actions
// OIDC token of .github/workflows/release.yaml. A dispatch from release-please
// runs it from main; a tag pushed by hand runs it from that tag.
const (
	signerWorkflow = "https://github.com/" + Repo + "/.github/workflows/release.yaml@"
	signerIssuer   = "https://token.actions.githubusercontent.com"
)

// Fulcio certificate extensions carrying the OIDC issuer: the original raw
// string, and its DER-encoded successor.
var (
	oidIssuerV1 = asn1.ObjectIdentifier{1, 3, 6, 1, 4, 1, 57264, 1, 1}
	oidIssuerV2 = asn1.ObjectIdentifier{1, 3, 6, 1, 4, 1, 57264, 1, 8}
)

// Sigstore's public-good roots, from sigstore/root-signing targets/trusted_root.json.
// The Fulcio chain is the one valid since 2022-04-13; the key is rekor.sigstore.dev's.
// Pinned rather than fetched over TUF: a release signed through other roots,
// such as a Rekor v2 shard, is refused until this list learns them.
const (
	fulcioChainPEM = `-----BEGIN CERTIFICATE-----
MIICGjCCAaGgAwIBAgIUALnViVfnU0brJasmRkHrn/UnfaQwCgYIKoZIzj0EAwMw
KjEVMBMGA1UEChMMc2lnc3RvcmUuZGV2MREwDwYDVQQDEwhzaWdzdG9yZTAeFw0y
MjA0MTMyMDA2MTVaFw0zMTEwMDUxMzU2NThaMDcxFTATBgNVBAoTDHNpZ3N0b3Jl
LmRldjEeMBwGA1UEAxMVc2lnc3RvcmUtaW50ZXJtZWRpYXRlMHYwEAYHKoZIzj0C
AQYFK4EEACIDYgAE8RVS/ysH+NOvuDZyPIZtilgUF9NlarYpAd9HP1vBBH1U5CV7
7LSS7s0ZiH4nE7Hv7ptS6LvvR/STk798LVgMzLlJ4HeIfF3tHSaexLcYpSASr1kS
0N/RgBJz/9jWCiXno3sweTAOBgNVHQ8BAf8EBAMCAQYwEwYDVR0lBAwwCgYIKwYB
BQUHAwMwEgYDVR0TAQH/BAgwBgEB/wIBADAdBgNVHQ4EFgQU39Ppz1YkEZb5qNjp
KFWixi4YZD8wHwYDVR0jBBgwFoAUWMAeX5FFpWapesyQoZMi0CrFxfowCgYIKoZI
zj0EAwMDZwAwZAIwPCsQK4DYiZYDPIaDi5HFKnfxXx6ASSVmERfsynYBiX2X6SJR
nZU84/9DZdnFvvxmAjBOt6QpBlc4J/0DxvkTCqpclvziL6BCCPnjdlIB3Pu3BxsP
mygUY7Ii2zbdCdliiow=
-----END CERTIFICATE-----
-----BEGIN CERTIFICATE-----
MIIB9zCCAXygAwIBAgIUALZNAPFdxHPwjeDloDwyYChAO/4wCgYIKoZIzj0EAwMw
KjEVMBMGA1UEChMMc2lnc3RvcmUuZGV2MREwDwYDVQQDEwhzaWdzdG9yZTAeFw0y
MTEwMDcxMzU2NTlaFw0zMTEwMDUxMzU2NThaMCoxFTATBgNVBAoTDHNpZ3N0b3Jl
LmRldjERMA8GA1UEAxMIc2lnc3RvcmUwdjAQBgcqhkjOPQIBBgUrgQQAIgNiAAT7
XeFT4rb3PQGwS4IajtLk3/OlnpgangaBclYpsYBr5i+4ynB07ceb3LP0OIOZdxex
X69c5iVuyJRQ+Hz05yi+UF3uBWAlHpiS5sh0+H2GHE7SXrk1EC5m1Tr19L9gg92j
YzBhMA4GA1UdDwEB/wQEAwIBBjAPBgNVHRMBAf8EBTADAQH/MB0GA1UdDgQWBBRY
wB5fkUWlZql6zJChkyLQKsXF+jAfBgNVHSMEGDAWgBRYwB5fkUWlZql6zJChkyLQ
KsXF+jAKBggqhkjOPQQDAwNpADBmAjEAj1nHeXZp+13NWBNa+EDsDP8G1WWg1tCM
WP/WHPqpaVo0jhsweNFZgSs0eE7wYI4qAjEA2WB9ot98sIkoF3vZYdd3/VtWB5b9
TNMea7Ix/stJ5TfcLLeABLE4BNJOsQ4vnBHJ
-----END CERTIFICATE-----
`
	rekorKeyPEM = `-----BEGIN PUBLIC KEY-----
MFkwEwYHKoZIzj0CAQYIKoZIzj0DAQcDQgAE2G2Y+2tabdTV5BcGiBIx0a9fAFwr
kBbmLSGtks4L3qX6yYY0zufBnhC8Ur/iy55GhWP/9A/bY2LhC30M9+RYtw==
-----END PUBLIC KEY-----
`
)

// Trust is what a release signature is checked against: the certificate
// authority that issues signing certificates, and the transparency logs whose
// timestamps prove a certificate was valid when it signed.
type Trust struct {
	Roots         *x509.CertPool
	Intermediates *x509.CertPool
	// Logs maps a log's ID, the hex SHA-256 of its DER public key, to that key.
	Logs map[string]*ecdsa.PublicKey
}

// PublicGood is the trust that published releases are signed under.
func PublicGood() Trust {
	t, err := NewTrust([]byte(fulcioChainPEM), [][]byte{[]byte(rekorKeyPEM)})
	if err != nil {
		panic(fmt.Sprintf("selfupdate: pinned sigstore roots: %v", err))
	}
	return t
}

// NewTrust builds a Trust from a PEM certificate chain, with self-signed
// certificates taken as roots and the rest as intermediates, and PEM log keys.
func NewTrust(chainPEM []byte, logKeysPEM [][]byte) (Trust, error) {
	t := Trust{Roots: x509.NewCertPool(), Intermediates: x509.NewCertPool(), Logs: map[string]*ecdsa.PublicKey{}}
	for rest := chainPEM; ; {
		var block *pem.Block
		block, rest = pem.Decode(rest)
		if block == nil {
			break
		}
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return Trust{}, fmt.Errorf("parsing a ca certificate: %w", err)
		}
		if bytes.Equal(cert.RawIssuer, cert.RawSubject) {
			t.Roots.AddCert(cert)
		} else {
			t.Intermediates.AddCert(cert)
		}
	}
	for _, k := range logKeysPEM {
		block, _ := pem.Decode(k)
		if block == nil {
			return Trust{}, errors.New("a log key is not pem")
		}
		pub, err := x509.ParsePKIXPublicKey(block.Bytes)
		if err != nil {
			return Trust{}, fmt.Errorf("parsing a log key: %w", err)
		}
		ec, ok := pub.(*ecdsa.PublicKey)
		if !ok {
			return Trust{}, errors.New("a log key is not ecdsa")
		}
		id := sha256.Sum256(block.Bytes)
		t.Logs[hex.EncodeToString(id[:])] = ec
	}
	return t, nil
}

// bundle is the part of a Sigstore bundle (v0.1 to v0.3, JSON) this checks.
type bundle struct {
	VerificationMaterial struct {
		Certificate struct {
			RawBytes []byte `json:"rawBytes"`
		} `json:"certificate"`
		X509CertificateChain struct {
			Certificates []struct {
				RawBytes []byte `json:"rawBytes"`
			} `json:"certificates"`
		} `json:"x509CertificateChain"`
		TlogEntries []tlogEntry `json:"tlogEntries"`
	} `json:"verificationMaterial"`
	MessageSignature struct {
		MessageDigest struct {
			Algorithm string `json:"algorithm"`
			Digest    []byte `json:"digest"`
		} `json:"messageDigest"`
		Signature []byte `json:"signature"`
	} `json:"messageSignature"`
}

type tlogEntry struct {
	LogIndex string `json:"logIndex"`
	LogID    struct {
		KeyID []byte `json:"keyId"`
	} `json:"logId"`
	KindVersion struct {
		Kind    string `json:"kind"`
		Version string `json:"version"`
	} `json:"kindVersion"`
	IntegratedTime   string `json:"integratedTime"`
	InclusionPromise struct {
		SignedEntryTimestamp []byte `json:"signedEntryTimestamp"`
	} `json:"inclusionPromise"`
	CanonicalizedBody []byte `json:"canonicalizedBody"`
}

// hashedRekord is the log entry that records a signature over a digest.
type hashedRekord struct {
	Kind string `json:"kind"`
	Spec struct {
		Data struct {
			Hash struct {
				Algorithm string `json:"algorithm"`
				Value     string `json:"value"`
			} `json:"hash"`
		} `json:"data"`
		Signature struct {
			Content   []byte `json:"content"`
			PublicKey struct {
				Content []byte `json:"content"`
			} `json:"publicKey"`
		} `json:"signature"`
	} `json:"spec"`
}

// VerifySignature checks that sigBundle is the release workflow's signature
// over sums: a certificate the trusted authority issued to that workflow, a
// signature by its key over exactly these bytes, and a log entry, timestamped
// by a trusted log, that records the same signature while the certificate was
// valid.
func VerifySignature(sums, sigBundle []byte, trust Trust) error {
	var b bundle
	if err := json.Unmarshal(sigBundle, &b); err != nil {
		return fmt.Errorf("reading the signature bundle: %w", err)
	}
	der := b.VerificationMaterial.Certificate.RawBytes
	if len(der) == 0 && len(b.VerificationMaterial.X509CertificateChain.Certificates) > 0 {
		der = b.VerificationMaterial.X509CertificateChain.Certificates[0].RawBytes
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		return fmt.Errorf("reading the signing certificate: %w", err)
	}
	digest := sha256.Sum256(sums)
	sig := b.MessageSignature.Signature
	key, ok := leaf.PublicKey.(*ecdsa.PublicKey)
	if !ok || !ecdsa.VerifyASN1(key, digest[:], sig) {
		return errors.New("the signature does not cover this checksum file")
	}
	if err := checkIdentity(leaf); err != nil {
		return err
	}
	signedAt, err := checkLogEntry(b.VerificationMaterial.TlogEntries, leaf, sig, digest[:], trust)
	if err != nil {
		return err
	}
	if _, err := leaf.Verify(x509.VerifyOptions{
		Roots:         trust.Roots,
		Intermediates: trust.Intermediates,
		CurrentTime:   signedAt,
		KeyUsages:     []x509.ExtKeyUsage{x509.ExtKeyUsageCodeSigning},
	}); err != nil {
		return fmt.Errorf("the signing certificate is not one sigstore issued: %w", err)
	}
	return nil
}

// checkIdentity refuses a certificate issued to anyone but the release workflow.
func checkIdentity(leaf *x509.Certificate) error {
	if len(leaf.URIs) != 1 {
		return errors.New("the signing certificate names no single workflow")
	}
	san := leaf.URIs[0].String()
	ref, ok := cutPrefixFold(san, signerWorkflow)
	if !ok || (ref != "refs/heads/main" && !strings.HasPrefix(ref, "refs/tags/v")) {
		return fmt.Errorf("the release was signed by %s, not by %s's release workflow", san, Repo)
	}
	if issuer := certIssuer(leaf); issuer != signerIssuer {
		return fmt.Errorf("the signing certificate was issued for %q, not GitHub Actions", issuer)
	}
	return nil
}

func cutPrefixFold(s, prefix string) (string, bool) {
	if len(s) < len(prefix) || !strings.EqualFold(s[:len(prefix)], prefix) {
		return "", false
	}
	return s[len(prefix):], true
}

func certIssuer(leaf *x509.Certificate) string {
	for _, ext := range leaf.Extensions {
		if ext.Id.Equal(oidIssuerV2) {
			var s string
			if _, err := asn1.Unmarshal(ext.Value, &s); err == nil {
				return s
			}
		}
	}
	for _, ext := range leaf.Extensions {
		if ext.Id.Equal(oidIssuerV1) {
			return string(ext.Value)
		}
	}
	return ""
}

// checkLogEntry finds a log entry a trusted log promised to include, recording
// this signature by this certificate over this digest, and returns when the
// log integrated it.
func checkLogEntry(entries []tlogEntry, leaf *x509.Certificate, sig, digest []byte, trust Trust) (time.Time, error) {
	last := errors.New("the signature carries no transparency log entry")
	for _, e := range entries {
		at, err := checkOneEntry(e, leaf, sig, digest, trust)
		if err == nil {
			return at, nil
		}
		last = err
	}
	return time.Time{}, last
}

func checkOneEntry(e tlogEntry, leaf *x509.Certificate, sig, digest []byte, trust Trust) (time.Time, error) {
	logID := hex.EncodeToString(e.LogID.KeyID)
	key, ok := trust.Logs[logID]
	if !ok {
		return time.Time{}, fmt.Errorf("the signature was logged in %s, a transparency log this tix does not trust", logID)
	}
	integrated, err := strconv.ParseInt(e.IntegratedTime, 10, 64)
	if err != nil {
		return time.Time{}, fmt.Errorf("reading the log entry time: %w", err)
	}
	index, err := strconv.ParseInt(e.LogIndex, 10, 64)
	if err != nil {
		return time.Time{}, fmt.Errorf("reading the log entry index: %w", err)
	}
	promise, err := json.Marshal(struct {
		Body           string `json:"body"`
		IntegratedTime int64  `json:"integratedTime"`
		LogID          string `json:"logID"`
		LogIndex       int64  `json:"logIndex"`
	}{base64.StdEncoding.EncodeToString(e.CanonicalizedBody), integrated, logID, index})
	if err != nil {
		return time.Time{}, err
	}
	promiseDigest := sha256.Sum256(promise)
	if !ecdsa.VerifyASN1(key, promiseDigest[:], e.InclusionPromise.SignedEntryTimestamp) {
		return time.Time{}, errors.New("the transparency log did not sign this entry")
	}
	var rec hashedRekord
	if err := json.Unmarshal(e.CanonicalizedBody, &rec); err != nil {
		return time.Time{}, fmt.Errorf("reading the log entry: %w", err)
	}
	logged, _ := pem.Decode(rec.Spec.Signature.PublicKey.Content)
	if rec.Kind != "hashedrekord" ||
		rec.Spec.Data.Hash.Algorithm != "sha256" ||
		rec.Spec.Data.Hash.Value != hex.EncodeToString(digest) ||
		!bytes.Equal(rec.Spec.Signature.Content, sig) ||
		logged == nil || !bytes.Equal(logged.Bytes, leaf.Raw) {
		return time.Time{}, errors.New("the transparency log entry records a different signature")
	}
	return time.Unix(integrated, 0), nil
}
