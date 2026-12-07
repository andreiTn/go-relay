package gotenberg

import (
	"strings"
	"testing"
	"time"
)

func TestRenderInvoice(t *testing.T) {
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)

	html, err := RenderInvoice("harbor-cafe", "abc123", start, end, 12, 60)
	if err != nil {
		t.Fatal(err)
	}
	out := string(html)

	want := []string{
		"Relay",
		"Harbor Cafe",
		"harbor-cafe",
		"abc123",
		"1 Dec 2026",
		"7 Dec 2026",
		">12<",
		"60 cents",
		"$0.60",
		"5 cents per unit",
	}
	for _, s := range want {
		if !strings.Contains(out, s) {
			t.Fatalf("missing %q in html:\n%s", s, out)
		}
	}
}

func TestFormatMoney(t *testing.T) {
	if got := formatMoney(60); got != "$0.60" {
		t.Fatalf("got %s", got)
	}
	if got := formatMoney(125); got != "$1.25" {
		t.Fatalf("got %s", got)
	}
}
