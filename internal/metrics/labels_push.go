package metrics

type PushOutcome int

const (
	PushOutcomeSuccess PushOutcome = iota
	PushOutcomeGone
	PushOutcomeError
)

func (o PushOutcome) String() string {
	switch o {
	case PushOutcomeSuccess:
		return "success"
	case PushOutcomeGone:
		return "gone"
	case PushOutcomeError:
		return "error"
	}

	return "unknown"
}

func allPushOutcomes() []PushOutcome {
	return []PushOutcome{PushOutcomeSuccess, PushOutcomeGone, PushOutcomeError}
}
