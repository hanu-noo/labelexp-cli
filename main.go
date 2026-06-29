package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "labelexp:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("labelexp", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	out := fs.String("out", "", "CSV output path")
	maxBytes := fs.Int("max-bytes", 0, "per-line byte cap")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("usage: labelexp data.jsonl --out review.csv")
	}
	if strings.TrimSpace(*out) == "" {
		return fmt.Errorf("--out is required")
	}
	in, err := os.Open(fs.Arg(0))
	if err != nil {
		return err
	}
	defer in.Close()
	dst, err := os.Create(*out)
	if err != nil {
		return err
	}
	defer dst.Close()
	stats, err := ExportJSONL(in, dst, ExportOptions{MaxLineBytes: *maxBytes})
	if err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, "wrote", stats.Written, "rows, skipped", stats.Skipped)
	return nil
}
