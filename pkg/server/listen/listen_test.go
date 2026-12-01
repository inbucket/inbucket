package listen

import "testing"

func TestNetwork(t *testing.T) {
	tests := map[string]string{
		"0.0.0.0:2500":         "tcp4",
		"127.0.0.1:2500":       "tcp4",
		":2500":                "tcp4",
		"[::]:2500":            "tcp6",
		"[::1]:2500":           "tcp6",
		"[fe80::1%eth0]:2500":  "tcp6",
		"[::ffff:127.0.0.1]:1": "tcp6",
		"localhost:2500":       "tcp",
		"mail.example.com:25":  "tcp",
		"not an address":       "tcp",
	}
	for addr, want := range tests {
		if got := Network(addr); got != want {
			t.Errorf("Network(%q) = %q, want %q", addr, got, want)
		}
	}
}
