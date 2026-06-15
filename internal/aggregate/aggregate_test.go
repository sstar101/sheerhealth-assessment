package aggregate

import (
	"testing"

	"sheerhealth/assignment/internal/model"
)

func TestAggregateMergesSameUserAcrossLines(t *testing.T) {
	key := model.UserKey{FirstName: "Alice", LastName: "Nguyen", DOB: "1995-07-15"}

	records := []model.NormalizedRecord{
		{
			User: key,
			Coverage: model.CoverageInfo{
				Status:        "active",
				EffectiveDate: "2026-01-01",
				EndDate:       "2026-12-31",
				IsCurrent:     true,
			},
		},
		{
			User: key,
			Benefit: &model.ServiceBenefit{
				ServiceType: "medical",
				Individual:  model.TierAmounts{YearlyDeductible: 100000, AmountSpent: 45000},
				CoPay:       int64Ptr(2000),
				CoInsurance: float64Ptr(0.15),
			},
		},
	}

	users := Aggregate(records)
	summary := users[key]
	if summary == nil {
		t.Fatal("expected summary for Alice")
	}
	if !summary.HasCoverage {
		t.Fatal("expected current coverage")
	}
	if len(summary.Services) != 1 {
		t.Fatalf("got %d services, want 1", len(summary.Services))
	}
}

func int64Ptr(v int64) *int64 { return &v }
func float64Ptr(v float64) *float64 { return &v }
