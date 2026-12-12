import { formatMoney, uncategorized } from "@/lib/format";
import { useCategorySpending } from "@/lib/queries/summary";

export function CategoryTotals({ category, hide }: { category: string; hide: string[] }) {
  const spending = useCategorySpending(hide);
  const match = category === uncategorized ? null : category;

  const totals = (spending.data?.currencies ?? []).flatMap((currency) =>
    currency.categories
      .filter((total) => total.category === match)
      .map((total) => formatMoney(total.spent, currency.currency)),
  );

  return (
    <p className="px-1 type-body text-muted-foreground tabular-nums">
      {totals.length === 0 ? "Nothing" : totals.join(" · ")} spent in the last 30 days
    </p>
  );
}
