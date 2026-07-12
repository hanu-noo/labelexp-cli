package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestExportJSONL(t *testing.T) {
	lines := []string{
		`{"id":"evt_1","label":"spam","text":"line one\nline two","source":"webhook","confidence":0.91}`,
		`{"id":"evt_2","label":"ham","text":"ok"}`,
		`{"id":"","label":"spam","text":"missing id"}`,
		`not json`,
		``,
	}
	input := strings.Join(lines, "\n")
	var out bytes.Buffer
	stats, err := ExportJSONL(strings.NewReader(input), &out, ExportOptions{})
	if err != nil {
		t.Fatalf("ExportJSONL: %v", err)
	}
	if stats.Written != 2 || stats.Skipped != 2 {
		t.Fatalf("stats = %+v, want 2 written and 2 skipped", stats)
	}
	want := `id,label,text,source,confidence
evt_1,spam,line one line two,webhook,0.91
evt_2,ham,ok,,
`
	if out.String() != want {
		t.Fatalf("csv mismatch: got %q want %q", out.String(), want)
	}
}

func TestExportJSONLMaxLineBytes(t *testing.T) {
	input := `{"id":"evt_1","label":"spam","text":"` + strings.Repeat("x", 80) + `"}`
	var out bytes.Buffer
	_, err := ExportJSONL(strings.NewReader(input), &out, ExportOptions{MaxLineBytes: 32})
	if err == nil {
		t.Fatal("expected scanner error for long line")
	}
}

func TestCompactText(t *testing.T) {
	got := compactText("  alpha\r\nbeta\t gamma  ")
	want := "alpha beta gamma"
	if got != want {
		t.Fatalf("compactText = %q, want %q", got, want)
	}
}

func TestFormatConfidence(t *testing.T) {
	if got := formatConfidence(0); got != "" {
		t.Fatalf("zero confidence = %q, want empty", got)
	}
	if got := formatConfidence(0.75); got != "0.75" {
		t.Fatalf("confidence = %q, want 0.75", got)
	}
}
