import { Card, CardContent } from "@/components/ui/card";
import { formatMoney, formatSignedMoney } from "@/lib/format";
import { formatDue, recurringCurrency } from "@/lib/recurring";
import type { RecurringSummary } from "@/lib/recurring";

function SummaryStat({ label, value }: { label: string; value: string }) {
  return (
    <div className="min-w-0 rounded-2xl bg-secondary px-3 py-2">
      <p className="truncate type-footnote text-muted-foreground">{label}</p>
      <p className="truncate type-headline tabular-nums">{value}</p>
    </div>
  );
}

function SummaryCard({ summary, now }: { summary: RecurringSummary; now: number }) {
  const currency = recurringCurrency(summary);

  return (
    <Card>
      <CardContent className="flex flex-col gap-4">
        <div>
          <p className="type-subheadline text-muted-foreground">
            Bills a month · {summary.currency}
          </p>
          <p className="truncate type-large-title font-bold tabular-nums">
            {formatMoney(summary.bills, currency)}
          </p>
        </div>
        <div className="grid grid-cols-2 gap-3">
          {summary.next === null ? null : (
            <SummaryStat
              label={`Next bill · ${formatDue(summary.next.nextExpected, now)}`}
              value={summary.next.merchant}
            />
          )}
          {summary.income === null ? null : (
            <SummaryStat
              label="Income a month"
              value={formatSignedMoney(summary.income, currency)}
            />
          )}
        </div>
      </CardContent>
    </Card>
  );
}

interface RecurringSummariesProps {
  summaries: RecurringSummary[];
  now: number;
}

export function RecurringSummaries({ summaries, now }: RecurringSummariesProps) {
  if (summaries.length === 0) {
    return null;
  }

  return (
    <section className="flex flex-col gap-3">
      {summaries.map((summary) => (
        <SummaryCard key={summary.currency} summary={summary} now={now} />
      ))}
    </section>
  );
}
