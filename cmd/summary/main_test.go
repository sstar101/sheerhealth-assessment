package main

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"sheerhealth/assignment/internal/aggregate"
	"sheerhealth/assignment/internal/decode"
	"sheerhealth/assignment/internal/output"
	"sheerhealth/assignment/internal/parse"
	"sheerhealth/assignment/internal/summarize"
)

func TestPipelineIntegration(t *testing.T) {
	ndjson := strings.Join([]string{
		`{"member":{"firstName":"Jane","lastName":"Doe","dateOfBirth":"1990-04-12"},"coverage":{"status":"active","effectiveDate":"2026-01-01","endDate":"2026-12-31"},"benefits":[{"serviceType":"medical","deductible":{"individual":{"yearly":1500,"spent":320},"family":{"yearly":3000,"spent":890}},"coPay":25,"coInsurance":0.2}]}`,
		`{"member":{"first_name":"John","last_name":"Smith","dob":"1985-07-22"},"coverage":{"status":"terminated","effectiveDate":"2024-01-01","endDate":"2024-12-31"},"benefits":[{"serviceType":"medical","deductible":{"individual":{"yearly":2000,"spent":2000}},"coPay":30,"coInsurance":25}]}`,
		`not valid json`,
	}, "\n")

	raw := base64.StdEncoding.EncodeToString([]byte(ndjson))
	lines, err := decode.DecodeNDJSON([]byte(raw))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}

	now := time.Date(2026, 6, 12, 0, 0, 0, 0, time.UTC)
	records, parseErrs := parse.ParseLinesAllBenefits(lines, now)
	if len(parseErrs) != 1 {
		t.Fatalf("expected 1 parse warning, got %d", len(parseErrs))
	}
	if len(records) < 2 {
		t.Fatalf("expected at least 2 records, got %d", len(records))
	}

	users := aggregate.Aggregate(records)
	summaries := summarize.Finalize(users)
	if len(summaries) != 2 {
		t.Fatalf("expected 2 users, got %d", len(summaries))
	}

	var buf bytes.Buffer
	if err := output.RenderText(&buf, summaries); err != nil {
		t.Fatalf("render: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "Jane Doe") {
		t.Fatal("expected Jane Doe in output")
	}
	if !strings.Contains(out, "John Smith") {
		t.Fatal("expected John Smith in output")
	}
	if !strings.Contains(out, "Remaining: $1180.00") {
		t.Fatalf("expected computed remaining for Jane, got:\n%s", out)
	}
}
