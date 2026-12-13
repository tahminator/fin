import { Link } from "react-router";

import { ErrorState } from "@/components/error-state";
import { ListRow, ListRowLabel, ListSection } from "@/components/list-section";
import { Skeleton } from "@/components/ui/skeleton";
import { formatMoney, formatSpendingCategory, uncategorized } from "@/lib/format";
import { useCategorySpending } from "@/lib/queries/summary";
import { hideSearchParams } from "@/lib/search-params";
import { summaryRangeDescription } from "@/lib/summary-range";
import type { SummaryRange } from "@/lib/summary-range";
import type { CategoryTotal, CurrencyCategorySpending } from "@/lib/types/api";

function share(spent: string, total: number): string {
  return `${Math.round((Number(spent) / total) * 100)}%`;
}

interface CategoryRowProps {
  total: CategoryTotal;
  currency: string;
  overall: number;
  hide: string[];
  range: SummaryRange;
}

function CategoryRow({ total, currency, overall, hide, range }: CategoryRowProps) {
  const name = formatSpendingCategory(total.category);

  return (
    <ListRow className="p-0 not-first:before:left-4">
      <Link
        to={{
          pathname: `/categories/${total.category ?? uncategorized}`,
          search: hideSearchParams(hide, range).toString(),
        }}
        state={{ title: name }}
        preventScrollReset
        className="flex min-h-13 w-full items-center gap-3 px-4 py-2 outline-none focus-visible:bg-accent active:bg-fill"
      >
        <ListRowLabel title={name} subtitle={share(total.spent, overall)} />
        <p className="shrink-0 type-body tabular-nums">{formatMoney(total.spent, currency)}</p>
      </Link>
    </ListRow>
  );
}

function CurrencySpending({
  spending,
  hide,
  range,
  showCurrency,
}: {
  spending: CurrencyCategorySpending;
  hide: string[];
  range: SummaryRange;
  showCurrency: boolean;
}) {
  const overall = spending.categories.reduce((sum, total) => sum + Number(total.spent), 0);

  return (
    <ListSection
      header={`Spending · ${summaryRangeDescription(range)}${showCurrency ? ` · ${spending.currency}` : ""}`}
      label="Spending by category"
    >
      {spending.categories.map((total) => (
        <CategoryRow
          key={total.category ?? uncategorized}
          total={total}
          currency={spending.currency}
          overall={overall}
          hide={hide}
          range={range}
        />
      ))}
    </ListSection>
  );
}

export function CategorySpendingSection({
  excludeAccountId,
  range,
}: {
  excludeAccountId: string[];
  range: SummaryRange;
}) {
  const spending = useCategorySpending(excludeAccountId, range);

  if (spending.isPending) {
    return <Skeleton className="h-52 w-full rounded-[26px] bg-card" />;
  }

  if (spending.isError) {
    return <ErrorState error={spending.error} onRetry={spending.refetch} />;
  }

  const { currencies } = spending.data;

  return currencies.map((currency) => (
    <CurrencySpending
      key={currency.currency}
      spending={currency}
      hide={excludeAccountId}
      range={range}
      showCurrency={currencies.length > 1}
    />
  ));
}
