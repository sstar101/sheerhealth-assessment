package parse

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var moneyClean = regexp.MustCompile(`[^0-9.\-]`)

func getString(obj map[string]any, keys ...string) string {
	for _, key := range keys {
		if v, ok := lookup(obj, key); ok {
			if s, ok := asString(v); ok && s != "" {
				return s
			}
		}
	}
	return ""
}

func lookup(obj map[string]any, dotted string) (any, bool) {
	parts := strings.Split(dotted, ".")
	var current any = obj
	for _, part := range parts {
		m, ok := current.(map[string]any)
		if !ok {
			return nil, false
		}
		val, ok := m[part]
		if !ok {
			return nil, false
		}
		current = val
	}
	return current, true
}

func asString(v any) (string, bool) {
	switch t := v.(type) {
	case string:
		return strings.TrimSpace(t), true
	case float64:
		if t == math.Trunc(t) {
			return strconv.FormatInt(int64(t), 10), true
		}
		return strconv.FormatFloat(t, 'f', -1, 64), true
	case json.Number:
		return t.String(), true
	case bool:
		return strconv.FormatBool(t), true
	default:
		return "", false
	}
}

func parseDOB(v any) (string, error) {
	s, ok := asString(v)
	if !ok || s == "" {
		return "", fmt.Errorf("missing date of birth")
	}

	formats := []string{
		"2006-01-02",
		"01/02/2006",
		"1/2/2006",
		"2006/01/02",
		time.RFC3339,
		"2006-01-02T15:04:05Z07:00",
	}
	for _, layout := range formats {
		if t, err := time.Parse(layout, s); err == nil {
			return t.Format("2006-01-02"), nil
		}
	}
	return "", fmt.Errorf("unrecognized DOB format: %q", s)
}

func parseDate(v any) string {
	s, ok := asString(v)
	if !ok || s == "" {
		return ""
	}
	if dob, err := parseDOB(v); err == nil {
		return dob
	}
	return s
}

func parseMoney(v any) (int64, error) {
	if v == nil {
		return 0, nil
	}

	switch t := v.(type) {
	case float64:
		return dollarsToCents(t), nil
	case json.Number:
		f, err := t.Float64()
		if err != nil {
			return 0, err
		}
		return dollarsToCents(f), nil
	case int:
		return int64(t), nil
	case int64:
		return t, nil
	case string:
		s := strings.TrimSpace(t)
		if s == "" {
			return 0, nil
		}
		clean := moneyClean.ReplaceAllString(s, "")
		if clean == "" || clean == "-" || clean == "." {
			return 0, nil
		}
		f, err := strconv.ParseFloat(clean, 64)
		if err != nil {
			return 0, err
		}
		if strings.Contains(s, ".") || strings.Contains(s, "$") {
			return dollarsToCents(f), nil
		}
		if f >= 1000 {
			return int64(f), nil
		}
		return dollarsToCents(f), nil
	default:
		return 0, fmt.Errorf("unsupported money type %T", v)
	}
}

func dollarsToCents(d float64) int64 {
	return int64(math.Round(d * 100))
}

func parsePercent(v any) (*float64, error) {
	if v == nil {
		return nil, nil
	}

	switch t := v.(type) {
	case float64:
		p := normalizePercent(t)
		return &p, nil
	case json.Number:
		f, err := t.Float64()
		if err != nil {
			return nil, err
		}
		p := normalizePercent(f)
		return &p, nil
	case int:
		p := normalizePercent(float64(t))
		return &p, nil
	case int64:
		p := normalizePercent(float64(t))
		return &p, nil
	case string:
		s := strings.TrimSpace(strings.TrimSuffix(t, "%"))
		if s == "" {
			return nil, nil
		}
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return nil, err
		}
		p := normalizePercent(f)
		return &p, nil
	default:
		return nil, fmt.Errorf("unsupported percent type %T", v)
	}
}

func normalizePercent(v float64) float64 {
	if v > 1 {
		return v / 100
	}
	return v
}

func firstMap(obj map[string]any, keys ...string) map[string]any {
	for _, key := range keys {
		if v, ok := lookup(obj, key); ok {
			if m, ok := v.(map[string]any); ok {
				return m
			}
		}
	}
	return nil
}

func asMap(v any) map[string]any {
	if m, ok := v.(map[string]any); ok {
		return m
	}
	return nil
}

func asSlice(v any) []any {
	if s, ok := v.([]any); ok {
		return s
	}
	return nil
}

func mergeMaps(maps ...map[string]any) map[string]any {
	out := make(map[string]any)
	for _, m := range maps {
		for k, v := range m {
			out[k] = v
		}
	}
	return out
}

func parseTierAmounts(obj map[string]any) (int64, int64, error) {
	if obj == nil {
		return 0, 0, nil
	}

	deductibleKeys := []string{"yearly", "yearlyDeductible", "annual", "annualDeductible", "total", "amount", "deductible"}
	spentKeys := []string{"spent", "amountSpent", "used", "applied", "met"}

	var yearly, spent int64
	var err error

	for _, key := range deductibleKeys {
		if v, ok := obj[key]; ok {
			yearly, err = parseMoney(v)
			if err != nil {
				return 0, 0, err
			}
			break
		}
	}

	for _, key := range spentKeys {
		if v, ok := obj[key]; ok {
			spent, err = parseMoney(v)
			if err != nil {
				return 0, 0, err
			}
			break
		}
	}

	return yearly, spent, nil
}

func isActiveStatus(status string) bool {
	s := strings.ToLower(strings.TrimSpace(status))
	switch s {
	case "active", "current", "enrolled", "yes", "true", "1":
		return true
	default:
		return false
	}
}

func isInactiveStatus(status string) bool {
	s := strings.ToLower(strings.TrimSpace(status))
	switch s {
	case "inactive", "terminated", "expired", "cancelled", "canceled", "no", "false", "0":
		return true
	default:
		return false
	}
}
