export const summaryRanges = [
  { value: "1d", label: "1D", description: "Past day", phrase: "in the past day", days: 1 },
  { value: "1w", label: "1W", description: "Past week", phrase: "in the past week", days: 7 },
  {
    value: "2w",
    label: "2W",
    description: "Past 2 weeks",
    phrase: "in the past 2 weeks",
    days: 14,
  },
  { value: "1m", label: "1M", description: "Past month", phrase: "in the past month", days: 30 },
  {
    value: "3m",
    label: "3M",
    description: "Past 3 months",
    phrase: "in the past 3 months",
    days: 90,
  },
  { value: "1y", label: "1Y", description: "Past year", phrase: "in the past year", days: 365 },
  { value: "all", label: "ALL", description: "All time", phrase: "in total", days: null },
] as const;

export type SummaryRange = (typeof summaryRanges)[number]["value"];

const defaultRange: SummaryRange = "1m";

function summaryRangeOption(range: string | null) {
  return summaryRanges.find((option) => option.value === range);
}

export function parseSummaryRange(value: string | null): SummaryRange {
  return summaryRangeOption(value)?.value ?? defaultRange;
}

export function summaryRangeDescription(range: SummaryRange): string {
  return summaryRangeOption(range)?.description ?? "";
}

export function summaryRangePhrase(range: SummaryRange): string {
  return summaryRangeOption(range)?.phrase ?? "";
}

export function summaryWindow(range: SummaryRange): { days: number } | { all: true } {
  const days = summaryRangeOption(range)?.days ?? null;

  return days === null ? { all: true } : { days };
}
