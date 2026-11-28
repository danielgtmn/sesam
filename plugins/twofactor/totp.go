package twofactor

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// Codes of authenticator apps (TOTP, RFC 6238) as nearly every app
// supports them: HMAC-SHA1, 6 digits, a new code every 30 seconds.
const (
	period = 30
	digits = 6
	// skew is how many periods before and after now are accepted, for
	// clocks that are a little off and codes typed at the turn.
	skew = 1
)

var b32 = base32.StdEncoding.WithPadding(base32.NoPadding)

// newSecret returns a random 160-bit key in base32, as apps take it.
func newSecret() string {
	key := make([]byte, 20)
	_, _ = rand.Read(key) // never fails, see crypto/rand
	return b32.EncodeToString(key)
}

// step is the number of the period t falls into.
func step(t time.Time) int64 { return t.Unix() / period }

// code is the TOTP of key for a period (RFC 4226, section 5.3).
func code(key []byte, step int64) string {
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], uint64(step))
	m := hmac.New(sha1.New, key)
	m.Write(msg[:])
	sum := m.Sum(nil)
	off := sum[len(sum)-1] & 0x0f
	v := binary.BigEndian.Uint32(sum[off:off+4]) & 0x7fffffff
	return fmt.Sprintf("%0*d", digits, v%1_000_000)
}

// match returns the period of now (± skew) after last whose code is c.
func match(secret string, c string, now time.Time, last int64) (int64, bool) {
	key, err := b32.DecodeString(secret)
	if err != nil {
		return 0, false
	}
	cur := step(now)
	for s := cur - skew; s <= cur+skew; s++ {
		if s > last && hmac.Equal([]byte(code(key, s)), []byte(c)) {
			return s, true
		}
	}
	return 0, false
}

// uri is the otpauth link (usually shown as a QR code) that adds the
// account to an authenticator app.
func uri(issuer, account, secret string) string {
	label := url.PathEscape(issuer) + ":" + url.PathEscape(account)
	if issuer == "" {
		label = url.PathEscape(account)
	}
	q := url.Values{}
	q.Set("secret", secret)
	if issuer != "" {
		q.Set("issuer", issuer)
	}
	q.Set("algorithm", "SHA1")
	q.Set("digits", fmt.Sprint(digits))
	q.Set("period", fmt.Sprint(period))
	return "otpauth://totp/" + label + "?" + q.Encode()
}

// isTOTP tells codes from an app (6 digits) from backup codes.
func isTOTP(c string) bool {
	if len(c) != digits {
		return false
	}
	return strings.Trim(c, "0123456789") == ""
}
