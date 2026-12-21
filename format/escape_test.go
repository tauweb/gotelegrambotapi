package format

import "testing"

func TestEscape(t *testing.T) {
	if HTML("A & <b>") != "A &amp; &lt;b&gt;" {
		t.Fatal("HTML")
	}
	if MarkdownV2("Hello_😀!\\") != "Hello\\_😀\\!\\\\" {
		t.Fatal("text")
	}
	if Code("x_`") != "x_\\`" {
		t.Fatal("code")
	}
	if LinkURL("https://a.b/)") != "https://a.b/\\)" {
		t.Fatal("url")
	}
}
