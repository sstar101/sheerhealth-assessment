package output

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strings"

	"sheerhealth/assignment/internal/model"
)

func RenderText(w io.Writer, summaries []*model.UserSummary) error {
	for i, summary := range summaries {
		if i > 0 {
			fmt.Fprintln(w)
		}
		if err := renderUserText(w, summary); err != nil {
			return err
		}
	}
	return nil
}

func renderUserText(w io.Writer, summary *model.UserSummary) error {
	fmt.Fprintf(w, "User: %s %s (DOB: %s)\n", summary.Key.FirstName, summary.Key.LastName, summary.Key.DOB)

	coverage := "No"
	if summary.HasCoverage {
		coverage = "Yes"
	}
	if summary.CoveragePeriod != "" {
		fmt.Fprintf(w, "Current coverage: %s (%s)\n", coverage, summary.CoveragePeriod)
	} else {
		fmt.Fprintf(w, "Current coverage: %s\n", coverage)
	}

	if len(summary.Services) == 0 {
		fmt.Fprintln(w, "  (no service benefits found)")
		return nil
	}

	for _, svc := range summary.Services {
		fmt.Fprintf(w, "\n  Service: %s\n", svc.ServiceType)
		renderTier(w, "Individual", svc.Individual)
		renderTier(w, "Family", svc.Family)
		renderCostShare(w, svc)
	}

	return nil
}

func renderTier(w io.Writer, label string, tier model.TierAmounts) {
	if !tier.HasData() {
		fmt.Fprintf(w, "    %s — N/A\n", padLabel(label))
		return
	}
	fmt.Fprintf(w, "    %s — Deductible: %s | Spent: %s | Remaining: %s\n",
		padLabel(label),
		formatMoney(tier.YearlyDeductible),
		formatMoney(tier.AmountSpent),
		formatMoney(tier.Remaining),
	)
}

func renderCostShare(w io.Writer, svc model.ServiceBenefit) {
	parts := make([]string, 0, 2)
	if svc.CoPay != nil {
		parts = append(parts, fmt.Sprintf("Co-pay: %s", formatMoney(*svc.CoPay)))
	} else {
		parts = append(parts, "Co-pay: N/A")
	}
	if svc.CoInsurance != nil {
		parts = append(parts, fmt.Sprintf("Co-insurance: %s", formatPercent(*svc.CoInsurance)))
	} else {
		parts = append(parts, "Co-insurance: N/A")
	}
	fmt.Fprintf(w, "    %s\n", strings.Join(parts, " | "))
}

func padLabel(label string) string {
	return label + strings.Repeat(" ", max(0, 10-len(label)))
}

func RenderJSON(w io.Writer, summaries []*model.UserSummary) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(summaries)
}

func formatMoney(cents int64) string {
	sign := ""
	if cents < 0 {
		sign = "-"
		cents = -cents
	}
	dollars := cents / 100
	remainder := cents % 100
	return fmt.Sprintf("%s$%d.%02d", sign, dollars, remainder)
}

func formatPercent(v float64) string {
	pct := v * 100
	if math.Mod(pct, 1) == 0 {
		return fmt.Sprintf("%.0f%%", pct)
	}
	return fmt.Sprintf("%.1f%%", pct)
}
