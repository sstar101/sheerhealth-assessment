package model

import "fmt"

type UserKey struct {
	FirstName string
	LastName  string
	DOB       string // normalized YYYY-MM-DD
}

func (k UserKey) String() string {
	return fmt.Sprintf("%s %s (%s)", k.FirstName, k.LastName, k.DOB)
}

func (k UserKey) IsValid() bool {
	return k.FirstName != "" && k.LastName != "" && k.DOB != ""
}

type TierAmounts struct {
	YearlyDeductible int64 // cents
	AmountSpent      int64
	Remaining        int64 // computed in summarize
}

func (t TierAmounts) HasData() bool {
	return t.YearlyDeductible > 0 || t.AmountSpent > 0
}

type ServiceBenefit struct {
	ServiceType string
	Individual  TierAmounts
	Family      TierAmounts
	CoPay       *int64
	CoInsurance *float64
}

type CoverageInfo struct {
	Status        string
	EffectiveDate string // YYYY-MM-DD
	EndDate       string // YYYY-MM-DD
	IsCurrent     bool
}

type UserSummary struct {
	Key            UserKey
	HasCoverage    bool
	CoveragePeriod string
	Services       []ServiceBenefit
}

type NormalizedRecord struct {
	User     UserKey
	Coverage CoverageInfo
	Benefit  *ServiceBenefit
}
