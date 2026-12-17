package arquivixnfse

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// DefaultWebhookTolerance is how far X-Arquivix-Timestamp may be from now
// before VerifySignatureV1 rejects the delivery.
const DefaultWebhookTolerance = 300 * time.Second

var (
	signatureV1RE = regexp.MustCompile(`^v1=([0-9a-f]{64})$`)
	timestampRE   = regexp.MustCompile(`^[0-9]{1,12}$`)
)

// WebhookVerifyOptions tunes VerifySignatureV1. Zero values mean the defaults:
// DefaultWebhookTolerance and time.Now().
type WebhookVerifyOptions struct {
	Tolerance time.Duration
	Now       time.Time
}

// VerifySignatureV1 reports whether a delivery carries a valid
// X-Arquivix-Signature-V1 ("v1=<hex>", the HMAC-SHA256 of
// "<timestamp>.<raw body>") and an X-Arquivix-Timestamp no further than the
// tolerance (default 5 minutes) from now, so a captured request cannot be
// replayed. The comparison is constant-time; bad input returns false and
// never panics.
//
//	ok := arquivixnfse.VerifySignatureV1(body,
//		r.Header.Get("X-Arquivix-Timestamp"),
//		r.Header.Get("X-Arquivix-Signature-V1"),
//		secret)
func VerifySignatureV1(rawBody []byte, timestampHeader, signatureHeader, secret string, opts ...WebhookVerifyOptions) bool {
	if secret == "" {
		return false
	}
	tolerance, now := DefaultWebhookTolerance, time.Now()
	if len(opts) > 0 {
		if opts[0].Tolerance > 0 {
			tolerance = opts[0].Tolerance
		}
		if !opts[0].Now.IsZero() {
			now = opts[0].Now
		}
	}
	timestamp := strings.TrimSpace(timestampHeader)
	if !timestampRE.MatchString(timestamp) {
		return false
	}
	sent, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return false
	}
	drift := now.Unix() - sent
	if drift < 0 {
		drift = -drift
	}
	if drift > int64(tolerance/time.Second) {
		return false
	}
	match := signatureV1RE.FindStringSubmatch(strings.TrimSpace(signatureHeader))
	if match == nil {
		return false
	}
	received, err := hex.DecodeString(match[1])
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(timestamp + "."))
	_, _ = mac.Write(rawBody)
	return subtle.ConstantTimeCompare(received, mac.Sum(nil)) == 1
}

// signatureRE matches the X-Arquivix-Signature header format: sha256=<hex>.
var signatureRE = regexp.MustCompile(`^sha256=([0-9a-f]{64})$`)

// VerifySignature reports whether signatureHeader is a valid HMAC-SHA256
// signature of rawBody under secret (the secret returned at webhook
// creation).
//
// The header is the value of X-Arquivix-Signature: "sha256=<hex>". The
// comparison is constant-time (crypto/subtle), so verification itself does
// not leak timing information. Malformed headers, an empty secret or a
// mismatch all return false — VerifySignature never panics.
//
// Deprecated: use VerifySignatureV1. X-Arquivix-Signature has no timestamp,
// so it does not stop replays, and the API sends it only until 2027-06-30.
//
//	signed := r.Header.Get("X-Arquivix-Signature")
//	if !arquivixnfse.VerifySignature(body, signed, secret) {
//		// reject
//	}
func VerifySignature(rawBody []byte, signatureHeader string, secret string) bool {
	if secret == "" || signatureHeader == "" {
		return false
	}
	match := signatureRE.FindStringSubmatch(strings.TrimSpace(signatureHeader))
	if match == nil {
		return false
	}
	received, err := hex.DecodeString(match[1])
	if err != nil || len(received) != sha256.Size {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(rawBody) // hash.Hash.Write never fails
	expected := mac.Sum(nil)
	return subtle.ConstantTimeCompare(received, expected) == 1
}
