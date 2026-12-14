import { slices, SpendingDonut } from "@/app/_components/home/spending-pie";
import { RangePicker } from "@/components/range-picker";
import { LoadingRegion } from "@/components/skeletons";
import { Card, CardContent } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { formatMoney } from "@/lib/format";
import { useSummaryRange } from "@/lib/hooks/use-summary-range";
import { useCategorySpending } from "@/lib/queries/summary";
import { summaryRangeDescription, summaryRanges } from "@/lib/summary-range";
import type { SummaryRange } from "@/lib/summary-range";

function SpendingOverviewContent({ hide, range }: { hide: string[]; range: SummaryRange }) {
  const spending = useCategorySpending(hide, range);

  if (spending.isPending) {
    return (
      <LoadingRegion label="Loading spending">
        <div className="flex flex-col gap-3">
          <div className="flex flex-col gap-1.5">
            <Skeleton className="h-4 w-28" />
            <Skeleton className="h-9 w-40" />
          </div>
          <Skeleton className="size-48 self-center rounded-full" />
        </div>
      </LoadingRegion>
    );
  }

  if (spending.isError || spending.data.currencies.length === 0) {
    return null;
  }

  return spending.data.currencies.map((currency) => {
    const data = slices(currency);
    const spent = data.reduce((sum, slice) => sum + slice.value, 0).toFixed(2);

    return (
      <section
        key={currency.currency}
        aria-label={currency.currency}
        className="flex flex-col gap-3"
      >
        <div>
          <p className="type-subheadline text-muted-foreground">
            Spent · {summaryRangeDescription(range)}
          </p>
          <p className="truncate type-large-title font-bold tabular-nums">
            {formatMoney(spent, currency.currency)}
          </p>
        </div>
        <SpendingDonut
          data={data}
          currency={currency.currency}
          className="h-48"
          keepTooltipInside
        />
      </section>
    );
  });
}

export function SpendingOverview({ hide }: { hide: string[] }) {
  const { range, setRange } = useSummaryRange();

  return (
    <Card>
      <CardContent className="flex flex-col gap-4">
        <SpendingOverviewContent hide={hide} range={range} />
        <RangePicker options={summaryRanges} range={range} onSelect={setRange} />
      </CardContent>
    </Card>
  );
}
