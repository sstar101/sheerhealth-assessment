package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"sheerhealth/assignment/internal/decode"
	"sheerhealth/assignment/internal/aggregate"
	"sheerhealth/assignment/internal/output"
	"sheerhealth/assignment/internal/parse"
	"sheerhealth/assignment/internal/summarize"
)

func main() {
	inputPath := flag.String("input", "data/sample.b64", "path to base64-encoded NDJSON file (use - for stdin)")
	format := flag.String("format", "text", "output format: text or json")
	asOf := flag.String("as-of", "", "reference date for coverage checks (YYYY-MM-DD); defaults to today")
	flag.Parse()

	now := time.Now()
	if *asOf != "" {
		parsed, err := time.Parse("2006-01-02", *asOf)
		if err != nil {
			log.Fatalf("invalid -as-of date: %v", err)
		}
		now = parsed
	}

	raw, err := decode.ReadInput(*inputPath)
	if err != nil {
		log.Fatalf("read input: %v", err)
	}

	lines, err := decode.DecodeNDJSON(raw)
	if err != nil {
		log.Fatalf("decode: %v", err)
	}

	records, parseErrs := parse.ParseLinesAllBenefits(lines, now)
	for _, e := range parseErrs {
		fmt.Fprintf(os.Stderr, "warning: %v\n", e)
	}

	if len(records) == 0 {
		log.Fatal("no valid records parsed")
	}

	users := aggregate.Aggregate(records)
	summaries := summarize.Finalize(users)

	switch *format {
	case "text":
		if err := output.RenderText(os.Stdout, summaries); err != nil {
			log.Fatalf("render text: %v", err)
		}
	case "json":
		if err := output.RenderJSON(os.Stdout, summaries); err != nil {
			log.Fatalf("render json: %v", err)
		}
	default:
		log.Fatalf("unknown format %q", *format)
	}
}
