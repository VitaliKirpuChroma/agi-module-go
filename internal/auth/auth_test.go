package auth

import "testing"

func TestBearerKey(t *testing.T) {
	b := NewBearerKey("secret")
	cases := map[string]bool{
		"Bearer secret":  true,
		"":               false,
		"secret":         false,
		"Bearer wrong":   false,
		"Bearer secret ": false,
		"bearer secret":  false,
	}
	for header, want := range cases {
		if got := b.Allow(header); got != want {
			t.Errorf("Allow(%q) = %v, want %v", header, got, want)
		}
	}
}

func TestEmptyKeyAllowsNoOne(t *testing.T) {
	b := NewBearerKey("")
	for _, header := range []string{"", "Bearer ", "Bearer"} {
		if b.Allow(header) {
			t.Errorf("Allow(%q) with no key", header)
		}
	}
}
