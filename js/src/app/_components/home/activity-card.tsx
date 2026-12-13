import { CashFlowChart } from "@/app/_components/home/cash-flow-chart";
import { SpendingPie } from "@/app/_components/home/spending-pie";
import { useSummaryRange } from "@/app/_hooks/use-summary-range";
import { ErrorState } from "@/components/error-state";
import { RangePicker } from "@/components/range-picker";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { useCashFlow, useCategorySpending } from "@/lib/queries/summary";
import { hideSearchParams } from "@/lib/search-params";
import { summaryRangeDescription, summaryRanges, summaryRangePhrase } from "@/lib/summary-range";
import type { SummaryRange } from "@/lib/summary-range";

function ActivityContent({ hide, range }: { hide: string[]; range: SummaryRange }) {
  const cashFlow = useCashFlow(hide, range);
  const spending = useCategorySpending(hide, range);

  if (cashFlow.isPending || spending.isPending) {
    return <Skeleton className="h-44 w-full rounded-2xl" />;
  }

  if (cashFlow.isError) {
    return <ErrorState error={cashFlow.error} onRetry={cashFlow.refetch} />;
  }

  if (spending.isError) {
    return <ErrorState error={spending.error} onRetry={spending.refetch} />;
  }

  const currencies = [
    ...new Set([
      ...cashFlow.data.currencies.map((flow) => flow.currency),
      ...spending.data.currencies.map((total) => total.currency),
    ]),
  ].toSorted();

  if (currencies.length === 0) {
    return (
      <p className="py-8 text-center type-body text-muted-foreground">
        No activity {summaryRangePhrase(range)}
      </p>
    );
  }

  return currencies.map((currency) => (
    <section key={currency} aria-label={currency} className="flex flex-col gap-2">
      {currencies.length > 1 ? (
        <p className="type-footnote font-semibold text-muted-foreground">{currency}</p>
      ) : null}
      <div className="grid grid-cols-2 gap-4">
        <CashFlowChart
          flow={cashFlow.data.currencies.find((flow) => flow.currency === currency)}
          currency={currency}
        />
        <SpendingPie
          spending={spending.data.currencies.find((total) => total.currency === currency)}
          currency={currency}
          to={{ pathname: "/spending", search: hideSearchParams(hide, range).toString() }}
        />
      </div>
    </section>
  ));
}

export function ActivityCard({ excludeAccountId }: { excludeAccountId: string[] }) {
  const range = useSummaryRange();

  return (
    <Card>
      <CardHeader>
        <CardTitle>Cash flow & spending</CardTitle>
        <CardDescription>{summaryRangeDescription(range)}</CardDescription>
      </CardHeader>
      <CardContent className="flex flex-col gap-4">
        <ActivityContent hide={excludeAccountId} range={range} />
        <RangePicker options={summaryRanges} range={range} />
      </CardContent>
    </Card>
  );
}
