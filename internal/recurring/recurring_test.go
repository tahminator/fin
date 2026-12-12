package recurring

import (
	"testing"
	"time"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/repository"
)

func recurringCandidates(merchant, amount string, start time.Time, step func(time.Time) time.Time, count int) []repository.RecurringCandidate {
	candidates := make([]repository.RecurringCandidate, 0, count)

	for date := start; len(candidates) < count; date = step(date) {
		candidates = append(candidates, repository.RecurringCandidate{Merchant: merchant, Amount: amount, Currency: "USD", PostedOn: date})
	}

	return candidates
}

func TestDetectRecurringCadences(t *testing.T) {
	start := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)
	monthly := recurringCandidates("Netflix", "-15.49", start, func(d time.Time) time.Time { return d.AddDate(0, 1, 0) }, 6)
	biweekly := recurringCandidates("ACME PAYROLL", "2500.00", start, func(d time.Time) time.Time { return d.AddDate(0, 0, 14) }, 8)
	yearly := recurringCandidates("Domain renewal", "-12.00", start, func(d time.Time) time.Time { return d.AddDate(1, 0, 0) }, 3)

	found := Detect(append(append(monthly, biweekly...), yearly...), 3)

	cadences := map[string]domain.RecurringCadence{}
	for _, s := range found {
		cadences[s.Merchant] = s.Cadence
	}

	want := map[string]domain.RecurringCadence{
		"Netflix":        domain.RecurringCadenceMonthly,
		"ACME PAYROLL":   domain.RecurringCadenceBiweekly,
		"Domain renewal": domain.RecurringCadenceYearly,
	}
	for merchant, cadence := range want {
		if cadences[merchant] != cadence {
			t.Errorf("%s cadence = %q, want %q (all: %v)", merchant, cadences[merchant], cadence, cadences)
		}
	}
}

func TestDetectRecurringToleratesJitterButNotAmountDrift(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	jitter := []int{0, 31, 59, 92, 120, 151}

	var jittered, drifting []repository.RecurringCandidate

	for i, day := range jitter {
		jittered = append(jittered, repository.RecurringCandidate{Merchant: "Gym", Amount: "-40.00", Currency: "USD", PostedOn: start.AddDate(0, 0, day)})
		drifting = append(drifting, repository.RecurringCandidate{Merchant: "Grocer", Amount: []string{"-12.00", "-80.00", "-35.00", "-150.00", "-9.00", "-60.00"}[i], Currency: "USD", PostedOn: start.AddDate(0, 0, day)})
	}

	found := Detect(append(jittered, drifting...), 3)

	if len(found) != 1 || found[0].Merchant != "Gym" || found[0].NextExpected.Format(time.DateOnly) != "2026-07-01" {
		t.Errorf("found = %+v, want only Gym, next expected 2026-07-01", found)
	}
}

func TestDetectRecurringNeedsMinimumOccurrences(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	two := recurringCandidates("Spotify", "-9.99", start, func(d time.Time) time.Time { return d.AddDate(0, 1, 0) }, 2)

	if found := Detect(two, 3); len(found) != 0 {
		t.Errorf("found = %+v, want nothing below min_occurrences", found)
	}
}

func TestDetectRecurringSortsSoonestFirst(t *testing.T) {
	monthly := func(d time.Time) time.Time { return d.AddDate(0, 1, 0) }
	rent := recurringCandidates("Rent", "-1800.00", time.Date(2026, 1, 20, 0, 0, 0, 0, time.UTC), monthly, 4)
	phone := recurringCandidates("Phone", "-45.00", time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC), monthly, 4)

	found := Detect(append(rent, phone...), 3)

	if len(found) != 2 || found[0].Merchant != "Phone" || found[1].Merchant != "Rent" {
		t.Fatalf("found = %+v, want Phone before Rent", found)
	}

	if found[0].Direction != domain.RecurringDirectionOutflow {
		t.Errorf("direction = %q, want outflow", found[0].Direction)
	}
}

func TestDetectRecurringSplitsTwoSubscriptionsAtOneMerchant(t *testing.T) {
	monthly := func(d time.Time) time.Time { return d.AddDate(0, 1, 0) }
	first := recurringCandidates("Contabo GmbH", "-7.35", time.Date(2026, 1, 9, 0, 0, 0, 0, time.UTC), monthly, 6)
	second := recurringCandidates("Contabo GmbH", "-6.75", time.Date(2026, 2, 21, 0, 0, 0, 0, time.UTC), monthly, 6)

	found := Detect(append(first, second...), 3)

	if len(found) != 2 {
		t.Fatalf("found = %+v, want two monthly series", found)
	}

	for _, series := range found {
		if series.Cadence != domain.RecurringCadenceMonthly || series.Occurrences != 6 {
			t.Errorf("series = %+v, want monthly with 6 payments", series)
		}
	}
}

func TestDetectRecurringIgnoresOneOffChargesAtTheSameMerchant(t *testing.T) {
	candidates := recurringCandidates("Cloudflare", "-0.63", time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC), func(d time.Time) time.Time { return d.AddDate(0, 1, 0) }, 6)
	candidates = append(candidates,
		repository.RecurringCandidate{Merchant: "Cloudflare", Amount: "-50.00", Currency: "USD", PostedOn: time.Date(2026, 6, 20, 0, 0, 0, 0, time.UTC)},
		repository.RecurringCandidate{Merchant: "Cloudflare", Amount: "-14.20", Currency: "USD", PostedOn: time.Date(2026, 7, 20, 0, 0, 0, 0, time.UTC)},
	)

	found := Detect(candidates, 3)

	if len(found) != 1 || found[0].TypicalAmount != "-0.63" || found[0].Occurrences != 6 {
		t.Errorf("found = %+v, want one series of 6 payments of -0.63", found)
	}
}

func TestDetectRecurringIgnoresFrequentPurchases(t *testing.T) {
	start := time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)

	var fares []repository.RecurringCandidate

	for day := range 23 {
		if day%7 == 5 || day%7 == 6 {
			continue
		}

		for range 2 {
			fares = append(fares, repository.RecurringCandidate{Merchant: "MTA", Amount: "-3.00", Currency: "USD", PostedOn: start.AddDate(0, 0, day)})
		}
	}

	if found := Detect(fares, 3); len(found) != 0 {
		t.Errorf("found = %+v, want nothing for daily fares", found)
	}
}

func TestDetectRecurringDropsASeriesThatWasReplaced(t *testing.T) {
	monthly := func(d time.Time) time.Time { return d.AddDate(0, 1, 0) }
	old := recurringCandidates("Gym", "-40.00", time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), monthly, 4)
	current := recurringCandidates("Gym", "-45.00", time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC), monthly, 4)

	found := Detect(append(old, current...), 3)

	if len(found) != 1 || found[0].TypicalAmount != "-45.00" {
		t.Errorf("found = %+v, want only the current -45.00 series", found)
	}
}

func TestDetectRecurringFindsASubscriptionAmongPurchasesAtTheSameMerchant(t *testing.T) {
	candidates := recurringCandidates("Uber", "-4.99", time.Date(2026, 6, 4, 0, 0, 0, 0, time.UTC), func(d time.Time) time.Time { return d.AddDate(0, 1, 0) }, 6)

	for i, amount := range []string{"-18.40", "-23.15", "-31.02", "-16.75", "-27.60", "-19.90", "-22.35", "-35.10", "-14.80", "-25.45", "-29.30", "-17.65"} {
		candidates = append(candidates, repository.RecurringCandidate{Merchant: "Uber", Amount: amount, Currency: "USD", PostedOn: time.Date(2026, 6, 9+i*11, 0, 0, 0, 0, time.UTC)})
	}

	found := Detect(candidates, 3)

	if len(found) != 1 || found[0].TypicalAmount != "-4.99" || found[0].Occurrences != 6 {
		t.Errorf("found = %+v, want one monthly series of -4.99", found)
	}
}
