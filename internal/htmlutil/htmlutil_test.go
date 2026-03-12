package htmlutil

import (
	"testing"
)

func TestStripTags_ParagraphToDoubleNewline(t *testing.T) {
	_ = t.Context()

	input := `<p>Hello world</p>`
	got := StripTags(input)
	want := "Hello world"
	if got != want {
		t.Errorf("StripTags(%q) = %q, want %q", input, got, want)
	}
}

func TestStripTags_MultipleParagraphs(t *testing.T) {
	_ = t.Context()

	input := `<p>First paragraph</p><p>Second paragraph</p>`
	got := StripTags(input)
	want := "First paragraph\n\nSecond paragraph"
	if got != want {
		t.Errorf("StripTags(%q) = %q, want %q", input, got, want)
	}
}

func TestStripTags_BrToNewline(t *testing.T) {
	_ = t.Context()

	input := `Line one<br>Line two`
	got := StripTags(input)
	want := "Line one\nLine two"
	if got != want {
		t.Errorf("StripTags(%q) = %q, want %q", input, got, want)
	}
}

func TestStripTags_BrSelfClosing(t *testing.T) {
	_ = t.Context()

	input := `Line one<br />Line two`
	got := StripTags(input)
	want := "Line one\nLine two"
	if got != want {
		t.Errorf("StripTags(%q) = %q, want %q", input, got, want)
	}
}

func TestStripTags_RemovesOtherTags(t *testing.T) {
	_ = t.Context()

	input := `<span>Hello</span> <strong>world</strong>`
	got := StripTags(input)
	want := "Hello world"
	if got != want {
		t.Errorf("StripTags(%q) = %q, want %q", input, got, want)
	}
}

func TestStripTags_UnescapesEntities(t *testing.T) {
	_ = t.Context()

	input := `Hello &amp; world &lt;3`
	got := StripTags(input)
	want := "Hello & world <3"
	if got != want {
		t.Errorf("StripTags(%q) = %q, want %q", input, got, want)
	}
}

func TestStripTags_Empty(t *testing.T) {
	_ = t.Context()

	got := StripTags("")
	if got != "" {
		t.Errorf("StripTags(%q) = %q, want %q", "", got, "")
	}
}

func TestUnescapeEntities(t *testing.T) {
	_ = t.Context()

	input := `&lt;p&gt;Hello &amp; world&lt;/p&gt;`
	got := UnescapeEntities(input)
	want := `<p>Hello & world</p>`
	if got != want {
		t.Errorf("UnescapeEntities(%q) = %q, want %q", input, got, want)
	}
}
