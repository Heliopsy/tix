// SPDX-License-Identifier: AGPL-3.0-or-later

package selfupdate_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math/big"
	"net/url"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/heliopsy/tix/internal/selfupdate"
)

// TestFetchRefusesUnsignedChecksums: a checksum file and an archive that agree
// with each other prove nothing when both come from the same host, so a
// release without the workflow's signature over the checksums is refused.
func TestFetchRefusesUnsignedChecksums(t *testing.T) {
	t.Parallel()
	archive := tarGz(t, []byte("payload"))
	name := selfupdate.ArchiveName("v9.9.9", runtime.GOOS, runtime.GOARCH)
	c := releaseWith(t, "v9.9.9", archive, sum(archive)+"  "+name+"\n", "")

	if _, err := c.Fetch(context.Background(), "v9.9.9"); err == nil {
		t.Fatal("Fetch installed a release whose checksum file carries no signature")
	}
}

// TestFetchRefusesASignatureOverOtherChecksums serves a genuine bundle from a
// real release beside a checksum file it did not sign.
func TestFetchRefusesASignatureOverOtherChecksums(t *testing.T) {
	t.Parallel()
	archive := tarGz(t, []byte("payload"))
	name := selfupdate.ArchiveName("v9.9.9", runtime.GOOS, runtime.GOARCH)
	c := releaseWith(t, "v9.9.9", archive, sum(archive)+"  "+name+"\n", fixtureBundle)
	c.Trust = nil

	if _, err := c.Fetch(context.Background(), "v9.9.9"); err == nil {
		t.Fatal("Fetch installed a release whose signature covers a different checksum file")
	}
}

// signer stands in for Fulcio, Rekor and the release workflow, so a release
// can be signed in a test and each part of the check driven on its own.
type signer struct {
	root, inter       *x509.Certificate
	rootKey, interKey *ecdsa.PrivateKey
	logKey            *ecdsa.PrivateKey
	trust             selfupdate.Trust
}

func newSigner(t *testing.T) *signer {
	t.Helper()
	s := &signer{rootKey: newKey(t), interKey: newKey(t), logKey: newKey(t)}
	s.root = issue(t, &x509.Certificate{
		Subject: pkix.Name{CommonName: "test root"}, IsCA: true, BasicConstraintsValid: true,
		KeyUsage: x509.KeyUsageCertSign,
	}, nil, s.rootKey, s.rootKey)
	s.inter = issue(t, &x509.Certificate{
		Subject: pkix.Name{CommonName: "test intermediate"}, IsCA: true, BasicConstraintsValid: true,
		KeyUsage: x509.KeyUsageCertSign, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageCodeSigning},
	}, s.root, s.interKey, s.rootKey)
	logDER, err := x509.MarshalPKIXPublicKey(&s.logKey.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	chain := append(pemOf("CERTIFICATE", s.inter.Raw), pemOf("CERTIFICATE", s.root.Raw)...)
	s.trust, err = selfupdate.NewTrust(chain, [][]byte{pemOf("PUBLIC KEY", logDER)})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func newKey(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

var serial atomic.Int64

func issue(t *testing.T, tmpl, parent *x509.Certificate, key, parentKey *ecdsa.PrivateKey) *x509.Certificate {
	t.Helper()
	tmpl.SerialNumber = big.NewInt(serial.Add(1))
	if tmpl.NotBefore.IsZero() {
		tmpl.NotBefore = time.Unix(1_700_000_000, 0)
		tmpl.NotAfter = time.Unix(2_000_000_000, 0)
	}
	if parent == nil {
		parent = tmpl
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, parent, &key.PublicKey, parentKey)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return cert
}

func pemOf(kind string, der []byte) []byte {
	return pem.EncodeToMemory(&pem.Block{Type: kind, Bytes: der})
}

// signing describes one signature; the zero value is the release workflow's.
type signing struct {
	san         string
	issuer      string
	loggedAt    int64
	otherCA     bool
	otherLog    bool
	logOther    bool
	logOtherSig bool
	logOtherKey bool
	forged      bool
	breakPromis bool
}

const workflowSAN = "https://github.com/Heliopsy/tix/.github/workflows/release.yaml@refs/heads/main"

// sign returns a bundle over sums shaped as cosign v3 writes it.
func (s *signer) sign(t *testing.T, sums string, o signing) string {
	t.Helper()
	if o.san == "" {
		o.san = workflowSAN
	}
	if o.issuer == "" {
		o.issuer = "https://token.actions.githubusercontent.com"
	}
	if o.loggedAt == 0 {
		o.loggedAt = 1_800_000_100
	}
	san, err := url.Parse(o.san)
	if err != nil {
		t.Fatal(err)
	}
	issuerExt, err := asn1.Marshal(o.issuer)
	if err != nil {
		t.Fatal(err)
	}
	ca, caKey := s.inter, s.interKey
	if o.otherCA {
		caKey = newKey(t)
		ca = issue(t, &x509.Certificate{
			Subject: pkix.Name{CommonName: "another authority"}, IsCA: true, BasicConstraintsValid: true,
			KeyUsage: x509.KeyUsageCertSign,
		}, nil, caKey, caKey)
	}
	leafKey := newKey(t)
	leaf := issue(t, &x509.Certificate{
		URIs:            []*url.URL{san},
		KeyUsage:        x509.KeyUsageDigitalSignature,
		ExtKeyUsage:     []x509.ExtKeyUsage{x509.ExtKeyUsageCodeSigning},
		NotBefore:       time.Unix(1_800_000_000, 0),
		NotAfter:        time.Unix(1_800_000_600, 0),
		ExtraExtensions: []pkix.Extension{{Id: asn1.ObjectIdentifier{1, 3, 6, 1, 4, 1, 57264, 1, 8}, Value: issuerExt}},
	}, ca, leafKey, caKey)

	digest := sha256.Sum256([]byte(sums))
	sig, err := ecdsa.SignASN1(rand.Reader, leafKey, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	if o.forged {
		sig, err = ecdsa.SignASN1(rand.Reader, newKey(t), digest[:])
		if err != nil {
			t.Fatal(err)
		}
	}
	loggedDigest, loggedSig := digest, sig
	if o.logOther {
		loggedDigest = sha256.Sum256([]byte("something else"))
	}
	if o.logOtherSig {
		loggedSig, err = ecdsa.SignASN1(rand.Reader, leafKey, digest[:])
		if err != nil {
			t.Fatal(err)
		}
	}
	loggedCert := leaf.Raw
	if o.logOtherKey {
		loggedCert = s.inter.Raw
	}
	body, err := json.Marshal(map[string]any{
		"apiVersion": "0.0.1", "kind": "hashedrekord",
		"spec": map[string]any{
			"data":      map[string]any{"hash": map[string]any{"algorithm": "sha256", "value": hex.EncodeToString(loggedDigest[:])}},
			"signature": map[string]any{"content": loggedSig, "publicKey": map[string]any{"content": pemOf("CERTIFICATE", loggedCert)}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	logKey := s.logKey
	if o.otherLog {
		logKey = newKey(t)
	}
	logDER, _ := x509.MarshalPKIXPublicKey(&s.logKey.PublicKey)
	logID := sha256.Sum256(logDER)
	promise := fmt.Sprintf(`{"body":%q,"integratedTime":%d,"logID":%q,"logIndex":42}`,
		base64.StdEncoding.EncodeToString(body), o.loggedAt, hex.EncodeToString(logID[:]))
	if o.breakPromis {
		promise += " "
	}
	promiseDigest := sha256.Sum256([]byte(promise))
	set, err := ecdsa.SignASN1(rand.Reader, logKey, promiseDigest[:])
	if err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(map[string]any{
		"mediaType": "application/vnd.dev.sigstore.bundle.v0.3+json",
		"verificationMaterial": map[string]any{
			"certificate": map[string]any{"rawBytes": leaf.Raw},
			"tlogEntries": []any{map[string]any{
				"logIndex":          "42",
				"logId":             map[string]any{"keyId": logID[:]},
				"kindVersion":       map[string]any{"kind": "hashedrekord", "version": "0.0.1"},
				"integratedTime":    strconv.FormatInt(o.loggedAt, 10),
				"inclusionPromise":  map[string]any{"signedEntryTimestamp": set},
				"canonicalizedBody": body,
			}},
		},
		"messageSignature": map[string]any{
			"messageDigest": map[string]any{"algorithm": "SHA2_256", "digest": digest[:]},
			"signature":     sig,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// TestVerifySignatureAcceptsARealRelease checks a bundle the release workflow
// actually published against the pinned public-good roots, so the parsing and
// the pins are proven against cosign's real output and not only against the
// test signer.
func TestVerifySignatureAcceptsARealRelease(t *testing.T) {
	t.Parallel()
	if err := selfupdate.VerifySignature([]byte(fixtureSums), []byte(fixtureBundle), selfupdate.PublicGood()); err != nil {
		t.Fatalf("the %s signature did not verify: %v", fixtureTag, err)
	}
	tampered := strings.Replace(fixtureSums, "linux_amd64", "linux_amd65", 1)
	if err := selfupdate.VerifySignature([]byte(tampered), []byte(fixtureBundle), selfupdate.PublicGood()); err == nil {
		t.Fatal("a changed checksum file verified against the original signature")
	}
}

func TestVerifySignature(t *testing.T) {
	t.Parallel()
	s := newSigner(t)
	const sums = "abc  tix_9.9.9_linux_amd64.tar.gz\n"
	cases := []struct {
		name string
		o    signing
		want string
	}{
		{name: "the release workflow on main", o: signing{}},
		{name: "the release workflow on a tag", o: signing{san: "https://github.com/heliopsy/tix/.github/workflows/release.yaml@refs/tags/v9.9.9"}},
		{name: "another repository", o: signing{san: "https://github.com/someone/tix/.github/workflows/release.yaml@refs/heads/main"}, want: "not by"},
		{name: "another workflow", o: signing{san: "https://github.com/Heliopsy/tix/.github/workflows/ci.yaml@refs/heads/main"}, want: "not by"},
		{name: "a branch other than main", o: signing{san: "https://github.com/Heliopsy/tix/.github/workflows/release.yaml@refs/heads/topic"}, want: "not by"},
		{name: "another oidc issuer", o: signing{issuer: "https://accounts.example.com"}, want: "not GitHub Actions"},
		{name: "a certificate from another authority", o: signing{otherCA: true}, want: "not one sigstore issued"},
		{name: "logged after the certificate expired", o: signing{loggedAt: 1_800_001_000}, want: "not one sigstore issued"},
		{name: "a log this tix does not trust", o: signing{otherLog: true}, want: "did not sign"},
		{name: "a log promise over other bytes", o: signing{breakPromis: true}, want: "did not sign"},
		{name: "a signature the certificate's key did not make", o: signing{forged: true}, want: "does not cover"},
		{name: "a log entry for another digest", o: signing{logOther: true}, want: "different signature"},
		{name: "a log entry for another signature", o: signing{logOtherSig: true}, want: "different signature"},
		{name: "a log entry for another certificate", o: signing{logOtherKey: true}, want: "different signature"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := selfupdate.VerifySignature([]byte(sums), []byte(s.sign(t, sums, tc.o)), s.trust)
			switch {
			case tc.want == "" && err != nil:
				t.Fatalf("refused: %v", err)
			case tc.want != "" && err == nil:
				t.Fatal("accepted")
			case tc.want != "" && !strings.Contains(err.Error(), tc.want):
				t.Fatalf("error = %q, want it to contain %q", err, tc.want)
			}
		})
	}
	if err := selfupdate.VerifySignature([]byte(sums+"x"), []byte(s.sign(t, sums, signing{})), s.trust); err == nil {
		t.Fatal("a signature verified over a checksum file it did not sign")
	}
}
