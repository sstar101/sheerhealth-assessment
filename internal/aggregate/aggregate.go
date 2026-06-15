package aggregate

import (
	"sort"
	"strings"

	"sheerhealth/assignment/internal/model"
)

func Aggregate(records []model.NormalizedRecord) map[model.UserKey]*model.UserSummary {
	users := make(map[model.UserKey]*model.UserSummary)

	for _, rec := range records {
		summary, ok := users[rec.User]
		if !ok {
			summary = &model.UserSummary{
				Key:      rec.User,
				Services: []model.ServiceBenefit{},
			}
			users[rec.User] = summary
		}

		mergeCoverage(summary, rec.Coverage)
		if rec.Benefit != nil {
			mergeBenefit(summary, *rec.Benefit)
		}
	}

	return users
}

func mergeCoverage(summary *model.UserSummary, cov model.CoverageInfo) {
	if cov.Status == "" && cov.EffectiveDate == "" && cov.EndDate == "" && !cov.IsCurrent {
		return
	}

	if cov.IsCurrent && !summary.HasCoverage {
		summary.HasCoverage = true
		summary.CoveragePeriod = formatPeriod(cov.EffectiveDate, cov.EndDate)
		return
	}

	if cov.IsCurrent && summary.HasCoverage {
		if covEffectiveAfter(cov, summary.CoveragePeriod) {
			summary.CoveragePeriod = formatPeriod(cov.EffectiveDate, cov.EndDate)
		}
		return
	}

	if !summary.HasCoverage && cov.EffectiveDate != "" {
		summary.CoveragePeriod = formatPeriod(cov.EffectiveDate, cov.EndDate)
	}
}

func covEffectiveAfter(cov model.CoverageInfo, existing string) bool {
	if cov.EffectiveDate == "" {
		return false
	}
	return formatPeriod(cov.EffectiveDate, cov.EndDate) != existing
}

func formatPeriod(start, end string) string {
	switch {
	case start != "" && end != "":
		return start + " to " + end
	case start != "":
		return start + " onward"
	case end != "":
		return "through " + end
	default:
		return ""
	}
}

func mergeBenefit(summary *model.UserSummary, benefit model.ServiceBenefit) {
	for i, existing := range summary.Services {
		if strings.EqualFold(existing.ServiceType, benefit.ServiceType) {
			summary.Services[i] = mergeServiceBenefit(existing, benefit)
			return
		}
	}
	summary.Services = append(summary.Services, benefit)
}

func mergeServiceBenefit(a, b model.ServiceBenefit) model.ServiceBenefit {
	out := a
	out.Individual = mergeTier(a.Individual, b.Individual)
	out.Family = mergeTier(a.Family, b.Family)

	if b.CoPay != nil {
		out.CoPay = b.CoPay
	}
	if b.CoInsurance != nil {
		out.CoInsurance = b.CoInsurance
	}
	return out
}

func mergeTier(a, b model.TierAmounts) model.TierAmounts {
	out := a
	if b.YearlyDeductible > 0 {
		out.YearlyDeductible = b.YearlyDeductible
	}
	if b.AmountSpent > 0 {
		out.AmountSpent = b.AmountSpent
	}
	return out
}

func SortedSummaries(users map[model.UserKey]*model.UserSummary) []*model.UserSummary {
	out := make([]*model.UserSummary, 0, len(users))
	for _, s := range users {
		out = append(out, s)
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
