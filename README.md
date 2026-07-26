# labelexp-cli

Export labeled JSONL rows into a compact CSV for review. The scanner skips blank lines and invalid JSON, flattens text to one line, and reports counts on stderr.

```sh
go run . data.jsonl --out review.csv
```

Columns: `id,label,text,source,confidence`.

Build a binary:

```sh
go build -o labelexp .
```

Invalid rows are skipped; I/O and scanner errors exit non-zero.
