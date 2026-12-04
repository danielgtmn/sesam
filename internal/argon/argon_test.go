package argon

import (
	"strings"
	"testing"
)

func TestHashAndVerify(t *testing.T) {
	for _, tc := range []struct {
		name   string
		cost   cost
		prefix string
	}{
		{"production", newCost(false), "$argon2id$v=19$m=65536,t=2,p=2$"},
		{"test binary", newCost(true), "$argon2id$v=19$m=8,t=1,p=1$"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := NewSlots(2)
			h, err := s.hash("correct horse", tc.cost)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.HasPrefix(h, tc.prefix) {
				t.Fatalf("unexpected format %q", h)
			}
			checkHash(t, s, h)
		})
	}
}

// Hash, as called by the plugins, uses the cheap parameters in test binaries.
func TestHashUsesTestCostInTests(t *testing.T) {
	if hashCost != newCost(true) {
		t.Fatalf("hashCost = %+v in a test binary", hashCost)
	}
	s := NewSlots(1)
	h, err := s.Hash("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(h, "$argon2id$v=19$m=8,t=1,p=1$") {
		t.Fatalf("unexpected format %q", h)
	}
	checkHash(t, s, h)
}

func checkHash(t *testing.T, s Slots, h string) {
	t.Helper()
	if !WellFormed(h) {
		t.Fatal("own hash not well formed")
	}
	if !s.Verify(h, "correct horse") {
		t.Fatal("right password rejected")
	}
	if s.Verify(h, "correct horsE") {
		t.Fatal("wrong password accepted")
	}
}

// A hash written by gpanel (same parameters and encoding) is accepted.
func TestVerifiesGpanelFormat(t *testing.T) {
	// Generated with gpanel's internal/passwd for the password "gpanel-password".
	const h = "$argon2id$v=19$m=65536,t=2,p=2$6IM2O4zQ9qunG8BfXBYmCQ$WiHMXjmHv7vHT6wuNZZT67E4xtv7lbfInnWXayAWmHc"
	if !WellFormed(h) {
		t.Fatal("not well formed")
	}
	s := NewSlots(1)
	if !s.Verify(h, "gpanel-password") {
		t.Fatal("gpanel hash rejected")
	}
}

func TestMalformedNeverMatches(t *testing.T) {
	s := NewSlots(1)
	for _, h := range []string{
		"",
		"plain",
		"$argon2i$v=19$m=65536,t=2,p=2$c2FsdA$a2V5a2V5a2V5a2V5a2V5",
		"$argon2id$v=18$m=65536,t=2,p=2$c2FsdA$a2V5a2V5a2V5a2V5a2V5",
		"$argon2id$v=19$m=4294967295,t=2,p=2$c2FsdA$a2V5a2V5a2V5a2V5a2V5",
		"$argon2id$v=19$m=65536,t=99,p=2$c2FsdA$a2V5a2V5a2V5a2V5a2V5",
		"$argon2id$v=19$m=65536,t=2,p=2$c2FsdA$a2V5",
		"$argon2id$v=19$m=65536,t=2,p=2$!!$a2V5a2V5a2V5a2V5a2V5",
	} {
		if WellFormed(h) || s.Verify(h, "x") {
			t.Errorf("%q accepted", h)
		}
	}
}
