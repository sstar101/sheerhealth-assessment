package parse

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"sheerhealth/assignment/internal/model"
)

func ParseLines(lines [][]byte, now time.Time) ([]model.NormalizedRecord, []error) {
	records := make([]model.NormalizedRecord, 0, len(lines))
	var errs []error

	for i, line := range lines {
		rec, err := ParseLine(line, now)
		if err != nil {
			errs = append(errs, fmt.Errorf("line %d: %w", i+1, err))
			continue
		}
		if rec != nil {
			records = append(records, *rec)
		}
	}

	return records, errs
}

func ParseLine(line []byte, now time.Time) (*model.NormalizedRecord, error) {
	var raw map[string]any
	if err := json.Unmarshal(line, &raw); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}

	user, err := extractUser(raw)
	if err != nil {
		return nil, err
	}
	if !user.IsValid() {
		return nil, fmt.Errorf("missing user identity fields")
	}

	coverage := extractCoverage(raw, now)
	benefits := extractBenefits(raw)

	if len(benefits) == 0 {
		return &model.NormalizedRecord{
			User:     user,
			Coverage: coverage,
			Benefit:  nil,
		}, nil
	}

	// Return first benefit on this line; additional benefits become separate records.
	rec := &model.NormalizedRecord{
		User:     user,
		Coverage: coverage,
		Benefit:  &benefits[0],
	}

	return rec, nil
}

func ParseLineAllBenefits(line []byte, now time.Time) ([]model.NormalizedRecord, error) {
	var raw map[string]any
	if err := json.Unmarshal(line, &raw); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}

	user, err := extractUser(raw)
	if err != nil {
		return nil, err
	}
	if !user.IsValid() {
		return nil, fmt.Errorf("missing user identity fields")
	}

	coverage := extractCoverage(raw, now)
	benefits := extractBenefits(raw)

	if len(benefits) == 0 {
		return []model.NormalizedRecord{{
			User:     user,
			Coverage: coverage,
			Benefit:  nil,
		}}, nil
	}

	out := make([]model.NormalizedRecord, 0, len(benefits))
	for i := range benefits {
		b := benefits[i]
		out = append(out, model.NormalizedRecord{
			User:     user,
			Coverage: coverage,
			Benefit:  &b,
		})
	}
	return out, nil
}

func ParseLinesAllBenefits(lines [][]byte, now time.Time) ([]model.NormalizedRecord, []error) {
	records := make([]model.NormalizedRecord, 0, len(lines))
	var errs []error

	for i, line := range lines {
		recs, err := ParseLineAllBenefits(line, now)
		if err != nil {
			errs = append(errs, fmt.Errorf("line %d: %w", i+1, err))
			continue
		}
		records = append(records, recs...)
	}

	return records, errs
}

func extractUser(raw map[string]any) (model.UserKey, error) {
	member := firstMap(raw, "member", "patient", "subscriber", "person", "user")
	root := mergeMaps(raw, member)

	first := getString(root, "firstName", "first_name", "givenName", "given_name", "fname")
	last := getString(root, "lastName", "last_name", "familyName", "family_name", "lname", "surname")
	dobRaw, _ := lookup(root, "dateOfBirth")
	if dobRaw == nil {
		dobRaw, _ = lookup(root, "dob")
	}
	if dobRaw == nil {
		dobRaw, _ = lookup(root, "birthDate")
	}
	if dobRaw == nil {
		dobRaw, _ = lookup(root, "birth_date")
	}

	dob, err := parseDOB(dobRaw)
	if err != nil {
		return model.UserKey{}, err
	}

	return model.UserKey{
		FirstName: strings.TrimSpace(first),
		LastName:  strings.TrimSpace(last),
		DOB:       dob,
	}, nil
}

func extractCoverage(raw map[string]any, now time.Time) model.CoverageInfo {
	cov := firstMap(raw, "coverage", "plan", "insurance", "enrollment")
	search := cov
	if search == nil {
		search = raw
	}

	status := getString(search, "status", "coverageStatus", "coverage_status", "state")
	effective := parseDate(firstNonEmpty(
		getString(search, "effectiveDate", "effective_date", "startDate", "start_date", "beginDate"),
		getString(raw, "effectiveDate", "effective_date", "startDate"),
	))
	end := parseDate(firstNonEmpty(
		getString(search, "endDate", "end_date", "terminationDate", "termination_date", "termDate"),
		getString(raw, "endDate", "end_date", "terminationDate"),
	))

	isCurrent := determineCurrentCoverage(search, raw, status, effective, end, now)

	if status == "" && isCurrent {
		status = "active"
	}

	return model.CoverageInfo{
		Status:        status,
		EffectiveDate: effective,
		EndDate:       end,
		IsCurrent:     isCurrent,
	}
}

func determineCurrentCoverage(cov, raw map[string]any, status, effective, end string, now time.Time) bool {
	today := truncateDate(now)

	if isInactiveStatus(status) {
		if end != "" {
			if endDate, err := time.Parse("2006-01-02", end); err == nil && truncateDate(endDate).Before(today) {
				return false
			}
		}
		return false
	}

	if isActiveStatus(status) {
		if end != "" {
			if endDate, err := time.Parse("2006-01-02", end); err == nil && truncateDate(endDate).Before(today) {
				return false
			}
		}
		if effective != "" {
			if effectiveDate, err := time.Parse("2006-01-02", effective); err == nil && truncateDate(effectiveDate).After(today) {
				return false
			}
		}
		return true
	}

	if end != "" {
		endDate, err := time.Parse("2006-01-02", end)
		if err == nil && !truncateDate(endDate).Before(today) {
			if effective != "" {
				effectiveDate, err := time.Parse("2006-01-02", effective)
				if err == nil && truncateDate(effectiveDate).After(today) {
					return false
				}
			}
			return true
		}
	}

	for _, m := range []map[string]any{cov, raw} {
		if m == nil {
			continue
		}
		currentFlag := getString(m, "current", "isCurrent", "is_current", "hasCoverage", "has_coverage")
		if strings.EqualFold(currentFlag, "true") || currentFlag == "1" || strings.EqualFold(currentFlag, "yes") {
			return true
		}
	}

	return false
}

func truncateDate(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func extractBenefits(raw map[string]any) []model.ServiceBenefit {
	if benefit := parseSingleBenefit(raw, getServiceType(raw)); benefit != nil {
		return []model.ServiceBenefit{*benefit}
	}

	for _, key := range []string{"benefits", "services", "serviceTypes", "service_types", "coverages", "plans"} {
		if items, ok := lookup(raw, key); ok {
			if list := asSlice(items); len(list) > 0 {
				return parseBenefitList(list)
			}
		}
	}

	return nil
}

func getServiceType(obj map[string]any) string {
	return getString(obj, "serviceType", "service_type", "type", "category", "benefitType", "benefit_type", "line", "insuranceLine")
}

func parseBenefitList(list []any) []model.ServiceBenefit {
	out := make([]model.ServiceBenefit, 0, len(list))
	for _, item := range list {
		m := asMap(item)
		if m == nil {
			continue
		}
		if b := parseSingleBenefit(m, getServiceType(m)); b != nil {
			out = append(out, *b)
		}
	}
	return out
}

func parseSingleBenefit(obj map[string]any, serviceType string) *model.ServiceBenefit {
	if serviceType == "" {
		serviceType = getServiceType(obj)
	}
	if serviceType == "" {
		serviceType = getString(obj, "name")
	}

	deductibleObj := firstMap(obj, "deductible", "deductibles", "costSharing", "cost_sharing")
	individualObj := firstMap(obj, "individual", "in_network_individual", "inNetworkIndividual")
	familyObj := firstMap(obj, "family", "in_network_family", "inNetworkFamily")

	if individualObj == nil && deductibleObj != nil {
		individualObj = firstMap(deductibleObj, "individual", "inNetworkIndividual", "in_network_individual")
	}
	if familyObj == nil && deductibleObj != nil {
		familyObj = firstMap(deductibleObj, "family", "inNetworkFamily", "in_network_family")
	}

	indYearly, indSpent, err := parseTierAmounts(individualObj)
	if err != nil {
		return nil
	}
	famYearly, famSpent, err := parseTierAmounts(familyObj)
	if err != nil {
		return nil
	}

	coPayRaw, _ := lookup(obj, "coPay")
	if coPayRaw == nil {
		coPayRaw, _ = lookup(obj, "co_pay")
	}
	if coPayRaw == nil {
		coPayRaw, _ = lookup(obj, "copay")
	}

	coInsRaw, _ := lookup(obj, "coInsurance")
	if coInsRaw == nil {
		coInsRaw, _ = lookup(obj, "co_insurance")
	}
	if coInsRaw == nil {
		coInsRaw, _ = lookup(obj, "coinsurance")
	}

	coPay, err := parseMoney(coPayRaw)
	if err != nil {
		return nil
	}
	coIns, err := parsePercent(coInsRaw)
	if err != nil {
		return nil
	}

	hasTier := indYearly > 0 || indSpent > 0 || famYearly > 0 || famSpent > 0
	hasCostShare := coPay > 0 || coIns != nil
	if serviceType == "" && !hasTier && !hasCostShare {
		return nil
	}
	if serviceType == "" {
		serviceType = "unknown"
	}

	var coPayPtr *int64
	if coPayRaw != nil {
		coPayPtr = &coPay
	}

	return &model.ServiceBenefit{
		ServiceType: strings.ToLower(strings.TrimSpace(serviceType)),
		Individual: model.TierAmounts{
			YearlyDeductible: indYearly,
			AmountSpent:      indSpent,
		},
		Family: model.TierAmounts{
			YearlyDeductible: famYearly,
			AmountSpent:      famSpent,
		},
		CoPay:       coPayPtr,
		CoInsurance: coIns,
	}
}
