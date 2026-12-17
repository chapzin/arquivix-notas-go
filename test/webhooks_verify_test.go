//lint:file-ignore SA1019 the deprecated verifier stays tested until 2027-06-30

package test

import (
	"strings"
	"testing"
	"time"

	arquivixnfse "github.com/chapzin/arquivix-notas-go"
)

// The known HMAC-SHA256 vector shared by every Arquivix SDK.
const (
	signedBody   = `{"type":"nfse.invoice.authorized","data":{"id":"inv_1"}}`
	signedSecret = "whsec_test_123"
	signedHeader = "sha256=8f9bd040d8f717b19618ab3395ddfa4b8c176b8dc863195227b88dd85426bbbc"
)

func TestVerifySignatureAcceptsKnownVector(t *testing.T) {
	if !arquivixnfse.VerifySignature([]byte(signedBody), signedHeader, signedSecret) {
		t.Error("expected the known HMAC-SHA256 vector to verify")
	}
}

func TestVerifySignatureRejectsTampering(t *testing.T) {
	tampered := strings.Replace(signedBody, "inv_1", "inv_2", 1)
	if arquivixnfse.VerifySignature([]byte(tampered), signedHeader, signedSecret) {
		t.Error("expected a tampered body to be rejected")
	}
	if arquivixnfse.VerifySignature([]byte(signedBody), signedHeader, "whsec_other") {
		t.Error("expected a wrong secret to be rejected")
	}
	// Flip one hex character of the signature.
	broken := signedHeader[:len(signedHeader)-1] + "0"
	if broken == signedHeader {
		broken = signedHeader[:len(signedHeader)-1] + "1"
	}
	if arquivixnfse.VerifySignature([]byte(signedBody), broken, signedSecret) {
		t.Error("expected a corrupted signature to be rejected")
	}
}

func TestVerifySignatureRejectsMalformedInput(t *testing.T) {
	for name, header := range map[string]string{
		"missing prefix":   strings.TrimPrefix(signedHeader, "sha256="),
		"bad hex":          "sha256=zzzz",
		"empty header":     "",
		"uppercase hex":    "sha256=" + strings.ToUpper(signedHeader[len("sha256="):]),
		"wrong length":     "sha256=abc",
		"other algorithm":  "sha512=8f9bd040d8f717b19618ab3395ddfa4b8c176b8dc863195227b88dd85426bbbc",
		"trailing garbage": signedHeader + "!",
	} {
		if arquivixnfse.VerifySignature([]byte(signedBody), header, signedSecret) {
			t.Errorf("%s: expected rejection of header %q", name, header)
		}
	}
	if arquivixnfse.VerifySignature([]byte(signedBody), signedHeader, "") {
		t.Error("expected an empty secret to be rejected")
	}
	if arquivixnfse.VerifySignature(nil, signedHeader, signedSecret) {
		t.Error("expected a nil body to be rejected against a non-empty signature")
	}
}

func TestVerifySignatureTrimsHeaderWhitespace(t *testing.T) {
	if !arquivixnfse.VerifySignature([]byte(signedBody), "  "+signedHeader+"\t", signedSecret) {
		t.Error("expected surrounding whitespace to be trimmed before matching")
	}
}

// The v1 vector (timestamp + body) shared by every Arquivix SDK.
const (
	v1Secret    = "whsec_test_123"
	v1Timestamp = "1797528000"
	v1Body      = `{"id":"evt_1","type":"nfse.invoice.authorized"}`
	v1Signature = "v1=426d10cefb4f5edfa3120727c67d6553affe160f8a5a86551f93e20c04b7f2a5"
)

var v1Now = time.Unix(1797528000, 0)

func verifyV1(body, timestamp, signature, secret string, now time.Time) bool {
	return arquivixnfse.VerifySignatureV1([]byte(body), timestamp, signature, secret, arquivixnfse.WebhookVerifyOptions{Now: now})
}

func TestVerifySignatureV1AcceptsKnownVector(t *testing.T) {
	if !verifyV1(v1Body, v1Timestamp, v1Signature, v1Secret, v1Now) {
		t.Fatal("expected the v1 vector to verify")
	}
}

func TestVerifySignatureV1Tolerance(t *testing.T) {
	cases := []struct {
		name  string
		shift time.Duration
		want  bool
	}{
		{"+300s", 300 * time.Second, true},
		{"-300s", -300 * time.Second, true},
		{"+6min", 6 * time.Minute, false},
		{"-6min", -6 * time.Minute, false},
	}
	for _, c := range cases {
		if got := verifyV1(v1Body, v1Timestamp, v1Signature, v1Secret, v1Now.Add(c.shift)); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
	wide := arquivixnfse.WebhookVerifyOptions{Now: v1Now.Add(6 * time.Minute), Tolerance: 10 * time.Minute}
	if !arquivixnfse.VerifySignatureV1([]byte(v1Body), v1Timestamp, v1Signature, v1Secret, wide) {
		t.Error("expected a 10-minute tolerance to accept +6min")
	}
}

func TestVerifySignatureV1Rejects(t *testing.T) {
	cases := map[string][4]string{
		"tampered body":     {strings.Replace(v1Body, "evt_1", "evt_2", 1), v1Timestamp, v1Signature, v1Secret},
		"wrong secret":      {v1Body, v1Timestamp, v1Signature, "whsec_other"},
		"empty secret":      {v1Body, v1Timestamp, v1Signature, ""},
		"missing timestamp": {v1Body, "", v1Signature, v1Secret},
		"non-numeric stamp": {v1Body, "abc", v1Signature, v1Secret},
		"fractional stamp":  {v1Body, "1797528000.5", v1Signature, v1Secret},
		"other timestamp":   {v1Body, "1797528001", v1Signature, v1Secret},
		"missing signature": {v1Body, v1Timestamp, "", v1Secret},
		"no v1= prefix":     {v1Body, v1Timestamp, v1Signature[3:], v1Secret},
		"sha256= prefix":    {v1Body, v1Timestamp, "sha256=" + v1Signature[3:], v1Secret},
		"uppercase hex":     {v1Body, v1Timestamp, "v1=" + strings.ToUpper(v1Signature[3:]), v1Secret},
		"short hex":         {v1Body, v1Timestamp, v1Signature[:len(v1Signature)-2], v1Secret},
		"non-hex signature": {v1Body, v1Timestamp, "v1=zzzz", v1Secret},
	}
	for name, c := range cases {
		if verifyV1(c[0], c[1], c[2], c[3], v1Now) {
			t.Errorf("%s: expected rejection", name)
		}
	}
}
