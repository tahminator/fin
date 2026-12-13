import { formatMoney, uncategorized } from "@/lib/format";
import { useCategorySpending } from "@/lib/queries/summary";
import { summaryRangePhrase } from "@/lib/summary-range";
import type { SummaryRange } from "@/lib/summary-range";

interface CategoryTotalsProps {
  category: string;
  hide: string[];
  range: SummaryRange;
}

export function CategoryTotals({ category, hide, range }: CategoryTotalsProps) {
  const spending = useCategorySpending(hide, range);
  const match = category === uncategorized ? null : category;

  const totals = (spending.data?.currencies ?? []).flatMap((currency) =>
    currency.categories
      .filter((total) => total.category === match)
      .map((total) => formatMoney(total.spent, currency.currency)),
  );

  return (
    <p className="px-1 type-body text-muted-foreground tabular-nums">
      {totals.length === 0 ? "Nothing" : totals.join(" · ")} spent {summaryRangePhrase(range)}
    </p>
  );
}
