package format

import "testing"

func TestClean(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"plain", "hello world", "hello world"},
		{"unicode kept", "héllo wörld ✓ 日本", "héllo wörld ✓ 日本"},
		{"escape removed", "a\x1b[31mb", "a[31mb"},
		{"bell removed", "a\x07b", "ab"},
		{"shift out removed", "a\x0eb\x0fc", "abc"},
		{"delete removed", "a\x7fb", "ab"},
		{"C1 character removed", "a\u009b2Jb", "a2Jb"},
		{"invalid byte replaced", "a\x9bb", "a\ufffdb"},
		{"tab and newline become spaces", "a\tb\nc", "a b c"},
		{"carriage return removed", "a\rb", "ab"},
		{"line and paragraph separators become spaces", "a\u2028b\u2029c", "a b c"},
		{"soft hyphen removed", "a\u00adb", "ab"},
		{"invisible characters removed", "a\u200bb\u2060c\ufeffd\u180ee", "abcde"},
		{"joiners kept", "a\u200cb\u200dc", "a\u200cb\u200dc"},
		{"override removed", "invoice_\u202egpj.exe", "invoice_gpj.exe"},
		{"embeddings removed", "a\u202ab\u202bc\u202cd\u202de", "abcde"},
		{"isolates removed", "a\u2066b\u2067c\u2068d\u2069e", "abcde"},
		{"direction marks kept", "a\u200eb\u200fc\u061cd", "a\u200eb\u200fc\u061cd"},
		{"right-to-left text kept", "שלום مرحبا", "שלום مرحبا"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Clean(tt.input); got != tt.want {
				t.Errorf("Clean(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestStripRemovesFormattingAndControls(t *testing.T) {
	if got, want := Strip("\x02bold\x02 \x034red\x0f \x1b[2Jend"), "bold red [2Jend"; got != want {
		t.Errorf("Strip = %q, want %q", got, want)
	}
}
