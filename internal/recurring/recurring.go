package recurring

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
	Lookback            = 395 * 24 * time.Hour
	DefaultOccurrences  = 3
	MaxCandidates       = 20000
	chainAmountDrift    = 0.25
	amountTolerance     = 0.15
	minimumAgreement    = 0.7
	minimumShare        = 0.5
	hoursPerDay         = 24
	weeklyOccurrences   = 6
	biweeklyOccurrences = 4
)

type recurringCadence struct {
	cadence     domain.RecurringCadence
	days        float64
	slack       float64
	occurrences int
}

var recurringCadences = []recurringCadence{
	{cadence: domain.RecurringCadenceWeekly, days: 7, slack: 1, occurrences: weeklyOccurrences},
	{cadence: domain.RecurringCadenceBiweekly, days: 14, slack: 1.5, occurrences: biweeklyOccurrences},
	{cadence: domain.RecurringCadenceMonthly, days: 30.44, slack: 5},
	{cadence: domain.RecurringCadenceQuarterly, days: 91.31, slack: 10},
	{cadence: domain.RecurringCadenceYearly, days: 365.25, slack: 15},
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

func Detect(candidates []repository.RecurringCandidate, minOccurrences int) []domain.RecurringSeries {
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

		groups[key] = append(groups[key], recurringOccurrence{amount: math.Abs(amount), raw: candidate.Amount, date: candidate.PostedOn, display: candidate.Merchant})
	}

	series := []domain.RecurringSeries{}

	for _, key := range order {
		series = append(series, detectGroup(key, groups[key], minOccurrences)...)
	}

	slices.SortStableFunc(series, func(a, b domain.RecurringSeries) int {
		return a.NextExpected.Compare(b.NextExpected)
	})

	return series
}

func detectGroup(key recurringKey, occurrences []recurringOccurrence, minOccurrences int) []domain.RecurringSeries {
	slices.SortStableFunc(occurrences, byDate)

	remaining := occurrences

	var found []domain.RecurringSeries

	for _, cadence := range recurringCadences {
		var unclaimed []recurringOccurrence

		for _, chain := range buildChains(remaining, cadence) {
			if series, ok := recurringSeries(key, cadence, chain, occurrences, max(minOccurrences, cadence.occurrences)); ok {
				found = append(found, series)

				continue
			}

			unclaimed = append(unclaimed, chain...)
		}

		slices.SortStableFunc(unclaimed, byDate)
		remaining = unclaimed
	}

	return withoutSuperseded(found)
}

func buildChains(occurrences []recurringOccurrence, cadence recurringCadence) [][]recurringOccurrence {
	var chains [][]recurringOccurrence

	for _, occurrence := range occurrences {
		best := -1
		bestMiss := 0.0

		for i, chain := range chains {
			last := chain[len(chain)-1]
			miss := math.Abs(occurrence.date.Sub(last.date).Hours()/hoursPerDay - cadence.days)

			if miss > cadence.slack || !within(occurrence.amount, last.amount, chainAmountDrift) {
				continue
			}

			if best == -1 || miss < bestMiss {
				best = i
				bestMiss = miss
			}
		}

		if best == -1 {
			chains = append(chains, []recurringOccurrence{occurrence})

			continue
		}

		chains[best] = append(chains[best], occurrence)
	}

	return chains
}

func recurringSeries(key recurringKey, cadence recurringCadence, chain, all []recurringOccurrence, minOccurrences int) (domain.RecurringSeries, bool) {
	if len(chain) < minOccurrences {
		return domain.RecurringSeries{}, false
	}

	first := chain[0]
	last := chain[len(chain)-1]

	amounts := make([]float64, len(chain))

	for i, occurrence := range chain {
		amounts[i] = occurrence.amount
	}

	typical := median(amounts)
	if agreement(amounts, typical, amountTolerance) < minimumAgreement {
		return domain.RecurringSeries{}, false
	}

	similar := 0

	for _, occurrence := range all {
		if !occurrence.date.Before(first.date) && !occurrence.date.After(last.date) && within(occurrence.amount, typical, chainAmountDrift) {
			similar++
		}
	}

	if float64(len(chain)) < float64(similar)*minimumShare {
		return domain.RecurringSeries{}, false
	}

	direction := domain.RecurringDirectionInflow

	if key.outflow {
		direction = domain.RecurringDirectionOutflow
	}

	return domain.RecurringSeries{
		Merchant:      last.display,
		Direction:     direction,
		Currency:      key.currency,
		TypicalAmount: closestRaw(chain, typical),
		Cadence:       cadence.cadence,
		Occurrences:   len(chain),
		FirstSeen:     first.date,
		LastSeen:      last.date,
		NextExpected:  last.date.Add(time.Duration(cadence.days*hoursPerDay) * time.Hour),
	}, true
}

func withoutSuperseded(found []domain.RecurringSeries) []domain.RecurringSeries {
	kept := make([]domain.RecurringSeries, 0, len(found))

	for _, series := range found {
		superseded := slices.ContainsFunc(found, func(other domain.RecurringSeries) bool {
			return other.FirstSeen.After(series.LastSeen)
		})

		if !superseded {
			kept = append(kept, series)
		}
	}

	return kept
}

func byDate(a, b recurringOccurrence) int {
	return a.date.Compare(b.date)
}

func within(value, target, tolerance float64) bool {
	return math.Abs(value-target) <= target*tolerance
}

func agreement(values []float64, target, tolerance float64) float64 {
	if len(values) == 0 {
		return 0
	}

	matching := 0

	for _, value := range values {
		if within(value, target, tolerance) {
			matching++
		}
	}

	return float64(matching) / float64(len(values))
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

	for _, occurrence := range occurrences[1:] {
		if math.Abs(occurrence.amount-target) < math.Abs(best.amount-target) {
			best = occurrence
		}
	}

	return best.raw
}

func normalizeMerchant(merchant string) string {
	return strings.Join(strings.Fields(strings.ToLower(merchant)), " ")
}
