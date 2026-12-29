package tui

import (
	"testing"
)

func TestFormatTrailingArg(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"empty input", "", ""},
		{"unknown command", "FAKECMD #chan hello", "FAKECMD #chan hello"},
		{"no syntax", "MOTD", "MOTD"},
		{"no excess args", "TOPIC #general", "TOPIC #general"},
		{"trailing joined", "TOPIC #general Hello, world!", "TOPIC #general :Hello, world!"},
		{"already prefixed", "TOPIC #general :Already prefixed", "TOPIC #general :Already prefixed"},
		{"multi-arg trailing", "KICK #chan user bad behavior", "KICK #chan user :bad behavior"},
		{"last token not string", "INVITE nick #chan extra", "INVITE nick #chan extra"},
		{"lowercase command", "topic #general Hello world", "topic #general :Hello world"},
		{"service no excess", "NS IDENTIFY myuser mypass", "NS IDENTIFY myuser mypass"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatTrailingArg(tt.input)
			if got != tt.want {
				t.Errorf("formatTrailingArg(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestExpandEnv(t *testing.T) {
	t.Setenv("FOO", "bar")
	t.Setenv("IRC_PASS", "secret123")
	t.Setenv("EMPTY", "")

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"no vars", "hello world", "hello world"},
		{"simple", "hello ${FOO} world", "hello bar world"},
		{"bare dollar ignored", "hello $FOO world", "hello $FOO world"},
		{"multiple vars", "${FOO} and ${IRC_PASS}", "bar and secret123"},
		{"adjacent to text", "pre${FOO}post", "prebarpost"},
		{"empty var value", "hello ${EMPTY} world", "hello  world"},
		{"unclosed brace", "hello ${FOO world", "hello ${FOO world"},
		{"nested dollar signs", "$$${FOO}", "$$bar"},
		{"only var", "${FOO}", "bar"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ExpandEnv(tt.input)
			if err != nil {
				t.Fatalf("ExpandEnv(%q) failed: %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("ExpandEnv(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}

	for _, input := range []string{"hello ${HERALD_TEST_NOT_SET} world", "hello ${} world"} {
		if got, err := ExpandEnv(input); err == nil {
			t.Errorf("ExpandEnv(%q) = %q, want an error for the variable that is not set", input, got)
		}
	}
}

func TestExpandSecrets(t *testing.T) {
	t.Setenv("IRC_PASS", "secret123")

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"oper", "OPER dane ${IRC_PASS}", "OPER dane secret123"},
		{"oper lowercase", "oper dane ${IRC_PASS}", "oper dane secret123"},
		{"service alias", "NS IDENTIFY ${IRC_PASS}", "NS IDENTIFY secret123"},
		{"service name", "nickserv identify ${IRC_PASS}", "nickserv identify secret123"},
		// Every line below is visible to other users, so the text stays as typed.
		{"raw privmsg", "PRIVMSG #chan :use ${IRC_PASS}", "PRIVMSG #chan :use ${IRC_PASS}"},
		{"raw notice", "NOTICE bob :${IRC_PASS}", "NOTICE bob :${IRC_PASS}"},
		{"msg command", "msg bob ${IRC_PASS}", "msg bob ${IRC_PASS}"},
		{"me command", "me waves ${IRC_PASS}", "me waves ${IRC_PASS}"},
		{"topic command", "topic ${IRC_PASS}", "topic ${IRC_PASS}"},
		{"quit reason", "quit ${IRC_PASS}", "quit ${IRC_PASS}"},
		{"tagged line", "@+draft/reply=x PRIVMSG #chan :${IRC_PASS}", "@+draft/reply=x PRIVMSG #chan :${IRC_PASS}"},
		{"not set, not expanded", "msg bob ${HERALD_TEST_NOT_SET}", "msg bob ${HERALD_TEST_NOT_SET}"},
		{"empty", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := expandSecrets(tt.input)
			if err != nil {
				t.Fatalf("expandSecrets(%q) failed: %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("expandSecrets(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}

	if got, err := expandSecrets("OPER dane ${HERALD_TEST_NOT_SET}"); err == nil {
		t.Errorf("expandSecrets sent %q, want an error for the variable that is not set", got)
	}
}
