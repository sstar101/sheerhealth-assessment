package summarize

import (
	"sort"
	"strings"

	"sheerhealth/assignment/internal/model"
)

func Finalize(users map[model.UserKey]*model.UserSummary) []*model.UserSummary {
	out := make([]*model.UserSummary, 0, len(users))
	for _, summary := range users {
		finalized := finalizeOne(summary)
		out = append(out, finalized)
	}

	sort.Slice(out, func(i, j int) bool {
		a, b := out[i].Key, out[j].Key
		if !strings.EqualFold(a.LastName, b.LastName) {
			return strings.ToLower(a.LastName) < strings.ToLower(b.LastName)
		}
		if !strings.EqualFold(a.FirstName, b.FirstName) {
			return strings.ToLower(a.FirstName) < strings.ToLower(b.FirstName)
		}
		return a.DOB < b.DOB
	})

	return out
}

func finalizeOne(summary *model.UserSummary) *model.UserSummary {
	out := *summary
	out.Services = make([]model.ServiceBenefit, len(summary.Services))
	copy(out.Services, summary.Services)

	for i := range out.Services {
		out.Services[i].Individual.Remaining = computeRemaining(
			out.Services[i].Individual.YearlyDeductible,
			out.Services[i].Individual.AmountSpent,
		)
		out.Services[i].Family.Remaining = computeRemaining(
			out.Services[i].Family.YearlyDeductible,
			out.Services[i].Family.AmountSpent,
		)
	}

	sort.Slice(out.Services, func(i, j int) bool {
		return out.Services[i].ServiceType < out.Services[j].ServiceType
	})

	return &out
}

func computeRemaining(deductible, spent int64) int64 {
	remaining := deductible - spent
	if remaining < 0 {
		return 0
	}
	return remaining
}
