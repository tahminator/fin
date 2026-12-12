package service

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/repository"
)

const (
	RecurringLookback           = 395 * 24 * time.Hour
	DefaultRecurringOccurrences = 3
	MaxRecurringCandidates      = 20000
	recurringCadenceTolerance   = 0.25
	recurringAmountTolerance    = 0.15
	recurringMinimumAgreement   = 0.7
	hoursPerDay                 = 24
)

type recurringCadence struct {
	cadence domain.RecurringCadence
	days    float64
}

var recurringCadences = []recurringCadence{
	{cadence: domain.RecurringCadenceWeekly, days: 7},
	{cadence: domain.RecurringCadenceBiweekly, days: 14},
	{cadence: domain.RecurringCadenceMonthly, days: 30.44},
	{cadence: domain.RecurringCadenceQuarterly, days: 91.31},
	{cadence: domain.RecurringCadenceYearly, days: 365.25},
}

type recurringKey struct {
	merchant string
	currency string
	outflow  bool
}

type recurringOccurrence struct {
	amount  float64
	raw     string
	date    time.Time
	display string
}

func DetectRecurring(candidates []repository.RecurringCandidate, minOccurrences int) []domain.RecurringSeries {
	groups := map[recurringKey][]recurringOccurrence{}

	var order []recurringKey

	for _, candidate := range candidates {
		amount, err := strconv.ParseFloat(candidate.Amount, 64)
		if err != nil || amount == 0 {
			continue
		}

		key := recurringKey{merchant: normalizeMerchant(candidate.Merchant), currency: candidate.Currency, outflow: amount < 0}

		if _, seen := groups[key]; !seen {
			order = append(order, key)
		}

		groups[key] = append(groups[key], recurringOccurrence{amount: amount, raw: candidate.Amount, date: candidate.PostedOn, display: candidate.Merchant})
	}

	series := []domain.RecurringSeries{}

	for _, key := range order {
		if found, ok := recurringSeries(key, groups[key], minOccurrences); ok {
			series = append(series, found)
		}
	}

	slices.SortStableFunc(series, func(a, b domain.RecurringSeries) int {
		return a.NextExpected.Compare(b.NextExpected)
	})

	return series
}

func recurringSeries(key recurringKey, occurrences []recurringOccurrence, minOccurrences int) (domain.RecurringSeries, bool) {
	if len(occurrences) < minOccurrences {
		return domain.RecurringSeries{}, false
	}

	slices.SortFunc(occurrences, func(a, b recurringOccurrence) int {
		return a.date.Compare(b.date)
	})

	gaps := make([]float64, 0, len(occurrences)-1)

	for i := 1; i < len(occurrences); i++ {
		gaps = append(gaps, occurrences[i].date.Sub(occurrences[i-1].date).Hours()/hoursPerDay)
	}

	match, ok := matchCadence(median(gaps))
	if !ok || agreement(gaps, match.days, recurringCadenceTolerance) < recurringMinimumAgreement {
		return domain.RecurringSeries{}, false
	}

	amounts := make([]float64, len(occurrences))

	for i, o := range occurrences {
		amounts[i] = math.Abs(o.amount)
	}

	typical := median(amounts)
	if agreement(amounts, typical, recurringAmountTolerance) < recurringMinimumAgreement {
		return domain.RecurringSeries{}, false
	}

	last := occurrences[len(occurrences)-1]
	direction := domain.RecurringDirectionInflow

	if key.outflow {
		direction = domain.RecurringDirectionOutflow
	}

	return domain.RecurringSeries{
		Merchant:      last.display,
		Direction:     direction,
		Currency:      key.currency,
		TypicalAmount: closestRaw(occurrences, typical),
		Cadence:       match.cadence,
		Occurrences:   len(occurrences),
		FirstSeen:     occurrences[0].date,
		LastSeen:      last.date,
		NextExpected:  last.date.Add(time.Duration(match.days*hoursPerDay) * time.Hour),
	}, true
}

func matchCadence(days float64) (recurringCadence, bool) {
	for _, c := range recurringCadences {
		if math.Abs(days-c.days) <= c.days*recurringCadenceTolerance {
			return c, true
		}
	}

	return recurringCadence{}, false
}

func agreement(values []float64, target, tolerance float64) float64 {
	if len(values) == 0 {
		return 0
	}

	within := 0

	for _, value := range values {
		if math.Abs(value-target) <= target*tolerance {
			within++
		}
	}

	return float64(within) / float64(len(values))
}

func median(values []float64) float64 {
	sorted := slices.Clone(values)
	slices.Sort(sorted)

	middle := len(sorted) / 2

	if len(sorted)%2 == 1 {
		return sorted[middle]
	}

	return (sorted[middle-1] + sorted[middle]) / 2
}

func closestRaw(occurrences []recurringOccurrence, target float64) string {
	best := occurrences[0]

	for _, o := range occurrences[1:] {
		if math.Abs(math.Abs(o.amount)-target) < math.Abs(math.Abs(best.amount)-target) {
			best = o
		}
	}

	return best.raw
}

func normalizeMerchant(merchant string) string {
	return strings.Join(strings.Fields(strings.ToLower(merchant)), " ")
}
