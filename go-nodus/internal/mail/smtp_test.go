package mail

import "testing"

// Only a server on this machine may skip STARTTLS: anywhere else the one-time links would cross the network in
// plaintext.
func TestIsLoopbackHost(t *testing.T) {
	cases := map[string]bool{
		"localhost":        true,
		"LOCALHOST":        true,
		"127.0.0.1":        true,
		"::1":              true,
		"smtp.example.com": false,
		"10.0.0.5":         false,
		"mailpit":          false,
		"":                 false,
	}

	for host, want := range cases {
		if got := isLoopbackHost(host); got != want {
			t.Errorf("isLoopbackHost(%q) = %v, want %v", host, got, want)
		}
	}
}
