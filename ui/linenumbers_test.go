package ui

import (
	"strings"
	"testing"

	"charm.land/glow/v3/utils"
)

func TestParseSetNumbers(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"set nu", "on"},
		{"set number", "on"},
		{"set nonu", "off"},
		{"set nonumber", "off"},
		{"set NU!", "toggle"},
		{"  set  nu!  ", "toggle"},
	} {
		got, ok := parseSetNumbers(tc.in)
		if !ok || got != tc.want {
			t.Errorf("parseSetNumbers(%q) = %q, %v; want %q", tc.in, got, ok, tc.want)
		}
	}
	for _, in := range []string{"set", "set nnumber", "set nu extra", "set!", "42", "50%"} {
		if _, ok := parseSetNumbers(in); ok {
			t.Errorf("parseSetNumbers(%q) accepted", in)
		}
	}
}

// rerender applies the current config to the content, as the command
// returned by the prompt does in the real model.
func rerender(t *testing.T, m *pagerModel) {
	t.Helper()
	out, _, err := glamourRender(*m, string(utils.RemoveFrontmatter([]byte(m.currentDocument.Body))), false)
	if err != nil {
		t.Fatal(err)
	}
	m.setContent(out)
}

func TestSetNumbersTogglesGutter(t *testing.T) {
	m := navPager(t, "# Title\n\n"+strings.Repeat("filler\n\n", 20))
	if m.common.cfg.ShowLineNumbers {
		t.Fatal("markdown starts with the gutter")
	}

	on := func(keys ...string) {
		m = press(m, keys...)
		rerender(t, &m)
	}
	on(typed(":set nu")...)
	if !m.common.cfg.ShowLineNumbers {
		t.Fatal(":set nu did not turn the gutter on")
	}
	// After turning the gutter on, :N must jump to the line numbered N.
	m = press(m, typed(":20")...)
	line := plainLines(m.viewport.GetContent())[m.viewport.YOffset()]
	if !strings.HasPrefix(strings.TrimSpace(line), "20 ") {
		t.Fatalf(":20 landed on %q, want the line numbered 20", strings.TrimSpace(line))
	}

	on(typed(":set nonu")...)
	if m.common.cfg.ShowLineNumbers {
		t.Fatal(":set nonu did not turn the gutter off")
	}
	on(typed(":set nu!")...)
	if !m.common.cfg.ShowLineNumbers {
		t.Fatal(":set nu! did not toggle the gutter on")
	}
	on(typed(":set nu!")...)
	if m.common.cfg.ShowLineNumbers {
		t.Fatal(":set nu! did not toggle the gutter off")
	}

	if m = press(m, typed(":set foo")...); !strings.Contains(m.statusMessage, "Unknown setting") {
		t.Fatalf("status=%q", m.statusMessage)
	}
	if m = press(m, typed(":x")...); !strings.Contains(m.statusMessage, "Not a line number") {
		t.Fatalf("status=%q", m.statusMessage)
	}
}

func TestSetNumbersAlwaysOnForCode(t *testing.T) {
	m := navPager(t, "package main\n")
	m.currentDocument.Note = "main.go"
	if !m.hasGutter() {
		t.Fatal("code files must show the gutter")
	}
	if m = press(m, typed(":set nonu")...); !strings.Contains(m.statusMessage, "always on") {
		t.Fatalf("status=%q", m.statusMessage)
	}
}
