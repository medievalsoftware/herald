package tui

import (
	"strings"
	"testing"

	"github.com/ergochat/irc-go/ircmsg"
	"github.com/medievalsoftware/herald/internal/client"
	"github.com/medievalsoftware/herald/internal/config"
)

// newTestModel returns a connected model with a window, so that View renders.
func newTestModel(t *testing.T) *model {
	t.Helper()
	m := New("wss://example.test", "me", "", config.Config{Timestamp: "15:04", UsersWidth: 20})
	m.connState = stateConnected
	m.width, m.height = 100, 30
	m.resize()
	return m
}

func feed(t *testing.T, m *model, lines ...string) {
	t.Helper()
	for _, line := range lines {
		msg, err := ircmsg.ParseLine(line)
		if err != nil {
			t.Fatalf("ParseLine(%q): %v", line, err)
		}
		m.Update(client.IRCMsg{Message: msg})
	}
}

// Text from the server must not carry an escape sequence to the terminal.
// The only escape sequences in a view are the ones Herald writes: colors
// (CSI ... m) and hyperlinks (OSC 8).
func TestServerTextCannotControlTheTerminal(t *testing.T) {
	const (
		clipboard = "\x1b]52;c;ZWNobyBwd25lZA==\x07"
		clear     = "\x1b[2J"
		title     = "\x1b]0;title\x07"
		c1        = "\u009b2J" // CSI as one C1 character
	)
	m := newTestModel(t)
	feed(t, m,
		":me!u@h JOIN #c",
		":irc.example.test 353 me = #c :@me evil ni"+clear+"ck",
		":irc.example.test 366 me #c :End of NAMES",
		":evil!u@h PRIVMSG #c :message "+clipboard+clear+title+c1+" end",
		":evil!u@h PRIVMSG #c :\x01ACTION waves "+clipboard+"\x01",
		":evil!u@h PRIVMSG #c :https://example.test/"+clipboard,
		":evil!u@h NOTICE #c :notice "+clear,
		":evil!u@h TOPIC #c :topic "+title,
		":ev"+clear+"il!u@h JOIN #c",
		":evil!u@h PART #c :reason "+clear,
		":evil!u@h QUIT :reason "+title,
		":irc.example.test 372 me :motd "+clipboard,
		":irc.example.test 999 me :unknown numeric "+clear,
		"@msgid=id"+`\s`+clear+" :evil!u@h PRIVMSG #c :tagged",
		":evil!u@h JOIN #d"+title,
	)
	m.Update(client.ErrorMsg{Err: errString("error " + clear)})

	views := map[string]string{"channel": m.View()}
	m.switchChannel(serverBuffer)
	views["server"] = m.View()
	m.Update(client.DisconnectedMsg{Err: errString("closed: " + clipboard)})
	views["overlay"] = m.View()

	for name, view := range views {
		for _, bad := range []string{"\x1b]52", "\x1b[2J", "\x1b]0;", "\u009b", "\x07", "\x01"} {
			if strings.Contains(view, bad) {
				t.Errorf("%s view contains %q from the server", name, bad)
			}
		}
	}

	// The text around each sequence is still shown.
	for _, want := range []string{"message", "end", "waves", "notice", "topic"} {
		if !strings.Contains(views["channel"], want) {
			t.Errorf("channel view lost the text %q", want)
		}
	}
}

type errString string

func (e errString) Error() string { return string(e) }

// A CTCP ACTION is found by its \x01 frame, so the filter must keep it.
func TestCleanIRCKeepsTheActionFrame(t *testing.T) {
	msg, err := ircmsg.ParseLine(":bob!u@h PRIVMSG #c :\x01ACTION \x02waves\x02\x01")
	if err != nil {
		t.Fatal(err)
	}
	got := cleanIRC(client.IRCMsg{Message: msg}).Params[1]
	if want := "\x01ACTION waves\x01"; got != want {
		t.Errorf("cleanIRC kept %q, want %q", got, want)
	}

	m := newTestModel(t)
	feed(t, m, ":me!u@h JOIN #c", ":bob!u@h PRIVMSG #c :\x01ACTION waves\x01")
	lines := m.chat.messages["#c"]
	if len(lines) == 0 || !lines[len(lines)-1].action || lines[len(lines)-1].content != "waves" {
		t.Errorf("the action was not stored as an action: %+v", lines)
	}
}

// Chat text is sent as typed. Only a command that carries a password expands.
func TestChatInputIsNotExpanded(t *testing.T) {
	t.Setenv("IRC_PASS", "secret123")
	m := newTestModel(t)
	feed(t, m, ":me!u@h JOIN #c")

	m.input.SetMode(modeChat)
	m.input.SetValue("my password is ${IRC_PASS}")
	m.handleInput()

	lines := m.chat.messages["#c"]
	last := lines[len(lines)-1].content
	if strings.Contains(last, "secret123") || !strings.Contains(last, "${IRC_PASS}") {
		t.Errorf("chat input was expanded: %q", last)
	}
}

// A command with a variable that is not set must not reach the server.
func TestUnsetVariableStopsTheCommand(t *testing.T) {
	m := newTestModel(t)
	feed(t, m, ":me!u@h JOIN #c")

	m.input.SetMode(modeRaw)
	m.input.SetValue("OPER dane ${HERALD_TEST_NOT_SET}")
	m.handleInput()

	lines := m.chat.messages["#c"]
	last := lines[len(lines)-1].content
	if !strings.Contains(last, "HERALD_TEST_NOT_SET") || !strings.Contains(last, "not set") {
		t.Errorf("want a message that names the variable, got %q", last)
	}
}

// A password from the environment must not go onto a plain connection.
func TestNoExpansionOnAPlainConnection(t *testing.T) {
	t.Setenv("IRC_PASS", "secret123")
	m := newTestModel(t)
	m.addr = "ws://irc.example.test"
	feed(t, m, ":me!u@h JOIN #c")

	m.input.SetMode(modeRaw)
	m.input.SetValue("OPER dane ${IRC_PASS}")
	m.handleInput()

	lines := m.chat.messages["#c"]
	last := lines[len(lines)-1].content
	if !strings.Contains(last, "not encrypted") {
		t.Errorf("want the refusal message, got %q", last)
	}
}

func TestScrollbackLimit(t *testing.T) {
	c := newChat("15:04")
	for i := 0; i < maxScrollback+25; i++ {
		c.AddMessage("#c", "bob", "x", "")
	}
	c.AddAction("#c", "bob", "waves", "")
	c.AddSystemMessage("#c", "newest")
	lines := c.messages["#c"]
	if len(lines) != maxScrollback {
		t.Fatalf("buffer holds %d lines, want %d", len(lines), maxScrollback)
	}
	if last := lines[len(lines)-1].content; last != "newest" {
		t.Errorf("the newest line is %q, want it kept", last)
	}

	// History goes in front, so a buffer that is full keeps none of it.
	c.PrependMessages("#c", []chatLine{{content: "old history"}})
	lines = c.messages["#c"]
	if len(lines) != maxScrollback || lines[0].content == "old history" {
		t.Errorf("history was kept above the limit: %d lines, first %q", len(lines), lines[0].content)
	}
}

// An override in a link must not reach the hyperlink that Herald writes.
// The terminal showed "exe.jpg" as the target and opened "gpj.exe".
func TestLinkHasNoDirectionOverride(t *testing.T) {
	m := newTestModel(t)
	feed(t, m, ":me!u@h JOIN #c", ":evil!u@h PRIVMSG #c :https://example.com/\u202egpj.exe")
	view := m.View()
	if strings.Contains(view, "\u202e") {
		t.Error("the view contains the override character")
	}
	if !strings.Contains(view, "\x1b]8;;https://example.com/gpj.exe\x1b\\") {
		t.Error("the hyperlink does not point to the address as written")
	}
}

// Every view starts with the sequence that turns automatic wrap off, so
// that a row the terminal draws too wide cannot scroll the screen.
func TestViewTurnsWrapOff(t *testing.T) {
	m := newTestModel(t)
	feed(t, m, ":me!u@h JOIN #c", ":bob!u@h PRIVMSG #c :hi")

	views := map[string]string{"channel": m.View()}
	m.Update(client.DisconnectedMsg{Err: errString("closed")})
	views["overlay"] = m.View()
	for name, view := range views {
		if !strings.HasPrefix(view, noWrap) {
			t.Errorf("%s view does not start with the wrap-off sequence", name)
		}
	}
}
