package twofactor

import (
	"net/url"
	"testing"
	"time"
)

// The SHA-1 test values of RFC 6238, appendix B (last 6 of 8 digits).
func TestCodeRFC6238(t *testing.T) {
	key := []byte("12345678901234567890")
	for _, tc := range []struct {
		unix int64
		want string
	}{
		{59, "287082"},
		{1111111109, "081804"},
		{1111111111, "050471"},
		{1234567890, "005924"},
		{2000000000, "279037"},
		{20000000000, "353130"},
	} {
		if got := code(key, step(time.Unix(tc.unix, 0))); got != tc.want {
			t.Errorf("%d: %s, want %s", tc.unix, got, tc.want)
		}
	}
}

func TestMatch(t *testing.T) {
	secret := newSecret()
	now := time.Unix(1_800_000_000, 0)
	c := Code(secret, now)
	if s, ok := match(secret, c, now, 0); !ok || s != step(now) {
		t.Fatalf("current code: %d %v", s, ok)
	}
	if _, ok := match(secret, c, now.Add(period*time.Second), 0); !ok {
		t.Error("code of the previous period is refused")
	}
	if _, ok := match(secret, c, now.Add(2*period*time.Second), 0); ok {
		t.Error("code two periods old is accepted")
	}
	if _, ok := match(secret, c, now, step(now)); ok {
		t.Error("used period is accepted again")
	}
	if _, ok := match(secret, "000000", now, 0); ok && c != "000000" {
		t.Error("wrong code accepted")
	}
}

func TestURI(t *testing.T) {
	u, err := url.Parse(uri("My App", "anna@example.com", "ABC"))
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if u.Scheme != "otpauth" || u.Host != "totp" || u.Path != "/My App:anna@example.com" ||
		q.Get("secret") != "ABC" || q.Get("issuer") != "My App" || q.Get("digits") != "6" {
		t.Fatalf("uri: %s", u)
	}
}

func TestNormalize(t *testing.T) {
	if got := normalize(" ABCD-efgh ijkl-MNOP "); got != "abcdefghijklmnop" {
		t.Error(got)
	}
	if !isTOTP(normalize("123 456")) || isTOTP("12345a") || isTOTP("1234567") {
		t.Error("isTOTP")
	}
}
