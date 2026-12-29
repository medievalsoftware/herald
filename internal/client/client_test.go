package client

import (
	"context"
	"strings"
	"testing"
)

// One call to Send must be one IRC line. The check runs before the
// connection is used, so that no part of the line leaves the process.
func TestSendRefusesMoreThanOneLine(t *testing.T) {
	c := New(func(any) {})
	for _, line := range []string{
		"PRIVMSG #c :hi\nOPER a b",
		"PRIVMSG #c :hi\r\nQUIT",
		"PRIVMSG #c :hi\rQUIT",
		"PRIVMSG #c :hi\x00",
	} {
		err := c.Send(context.Background(), line)
		if err == nil || !strings.Contains(err.Error(), "line break") {
			t.Errorf("Send(%q) = %v, want the line break error", line, err)
		}
	}
	if err := c.Send(context.Background(), "PRIVMSG #c :hi"); err == nil || !strings.Contains(err.Error(), "not connected") {
		t.Errorf("Send of one line = %v, want the not connected error", err)
	}
}

func TestPrivateTransport(t *testing.T) {
	tests := []struct {
		addr string
		want bool
	}{
		{"wss://irc.example.test", true},
		{"WSS://irc.example.test/path", true},
		{"https://irc.example.test", true},
		{"ws://localhost:8097", true},
		{"ws://127.0.0.1:8097", true},
		{"ws://127.8.9.10", true},
		{"ws://[::1]:8097", true},
		{"ws://irc.example.test", false},
		{"ws://192.168.1.10:8097", false},
		{"ws://localhost.example.test", false},
		{"http://irc.example.test", false},
		{"irc.example.test", false},
		{"tcp://127.0.0.1", false},
		{"", false},
	}
	for _, tt := range tests {
		if got := PrivateTransport(tt.addr); got != tt.want {
			t.Errorf("PrivateTransport(%q) = %v, want %v", tt.addr, got, tt.want)
		}
	}
}

func TestLoopbackHost(t *testing.T) {
	for host, want := range map[string]bool{
		"localhost": true, "127.0.0.1": true, "::1": true,
		"": false, "0.0.0.0": false, "::": false, "192.168.1.10": false, "example.test": false,
	} {
		if got := LoopbackHost(host); got != want {
			t.Errorf("LoopbackHost(%q) = %v, want %v", host, got, want)
		}
	}
}
