package main

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Record is one labeled JSONL row.
type Record struct {
	ID         string  `json:"id"`
	Label      string  `json:"label"`
	Text       string  `json:"text"`
	Source     string  `json:"source,omitempty"`
	Confidence float64 `json:"confidence,omitempty"`
}

// ExportOptions controls input scanning.
type ExportOptions struct {
	MaxLineBytes int
}

// Stats reports how many rows were written or skipped.
type Stats struct {
	Written int
	Skipped int
}

var csvHeader = []string{"id", "label", "text", "source", "confidence"}

// ExportJSONL reads labeled JSONL and writes a review CSV.
func ExportJSONL(r io.Reader, w io.Writer, opts ExportOptions) (Stats, error) {
	var stats Stats
	scanner := bufio.NewScanner(r)
	if opts.MaxLineBytes > 0 {
		scanner.Buffer(make([]byte, opts.MaxLineBytes), opts.MaxLineBytes)
	}
	cw := csv.NewWriter(w)
	if err := cw.Write(csvHeader); err != nil {
		return stats, err
	}
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		raw := strings.TrimSpace(scanner.Text())
		if raw == "" {
			continue
		}
		var rec Record
		if err := json.Unmarshal([]byte(raw), &rec); err != nil {
			stats.Skipped++
			continue
		}
		if !validRecord(rec) {
			stats.Skipped++
			continue
		}
		row := []string{
			strings.TrimSpace(rec.ID),
			strings.TrimSpace(rec.Label),
			compactText(rec.Text),
			strings.TrimSpace(rec.Source),
			formatConfidence(rec.Confidence),
		}
		if err := cw.Write(row); err != nil {
			return stats, err
		}
		stats.Written++
	}
	if err := scanner.Err(); err != nil {
		return stats, fmt.Errorf("scan line %d: %w", lineNo+1, err)
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		return stats, err
	}
	return stats, nil
}

func validRecord(rec Record) bool {
	return strings.TrimSpace(rec.ID) != "" && strings.TrimSpace(rec.Label) != ""
}

func compactText(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func formatConfidence(v float64) string {
	if v == 0 {
		return ""
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}
