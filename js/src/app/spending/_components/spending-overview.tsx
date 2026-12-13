import { slices, SpendingDonut } from "@/app/_components/home/spending-pie";
import { RangePicker } from "@/components/range-picker";
import { LoadingRegion } from "@/components/skeletons";
import { Card, CardContent } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { formatMoney } from "@/lib/format";
import { useSummaryRange } from "@/lib/hooks/use-summary-range";
import { useCategorySpending } from "@/lib/queries/summary";
import { summaryRanges } from "@/lib/summary-range";

export function SpendingOverview({ hide }: { hide: string[] }) {
  const { range, setRange } = useSummaryRange();
  const spending = useCategorySpending(hide, range);
  const currencies = spending.data?.currencies ?? [];

  return (
    <Card>
      <CardContent className="flex flex-col gap-4">
        {spending.isPending ? (
          <LoadingRegion label="Loading spending">
            <div className="flex flex-col items-center gap-3">
              <Skeleton className="h-8 w-36" />
              <Skeleton className="size-48 rounded-full" />
            </div>
          </LoadingRegion>
        ) : null}
        {currencies.map((currency) => {
          const data = slices(currency);
          const spent = data.reduce((sum, slice) => sum + slice.value, 0).toFixed(2);

          return (
            <section
              key={currency.currency}
              aria-label={currency.currency}
              className="flex flex-col items-center gap-3"
            >
              <p className="type-title2 font-bold tabular-nums">
                {formatMoney(spent, currency.currency)}
              </p>
              <SpendingDonut
                data={data}
                currency={currency.currency}
                className="h-48"
                keepTooltipInside
              />
            </section>
          );
        })}
        <RangePicker options={summaryRanges} range={range} onSelect={setRange} />
      </CardContent>
    </Card>
  );
}
