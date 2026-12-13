import { Link } from "react-router";

import { EmptyState } from "@/components/empty-state";
import { ErrorState } from "@/components/error-state";
import { ListRow, ListRowLabel, ListSection } from "@/components/list-section";
import { ListSkeleton, LoadingRegion } from "@/components/skeletons";
import { formatMoney, formatSpendingCategory, uncategorized } from "@/lib/format";
import { useCategorySpending } from "@/lib/queries/summary";
import { hideSearchParams } from "@/lib/search-params";
import { summaryRangeDescription, summaryRangePhrase } from "@/lib/summary-range";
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
}

function CategoryRow({ total, currency, overall, hide }: CategoryRowProps) {
  const name = formatSpendingCategory(total.category);

  return (
    <ListRow className="p-0 not-first:before:left-4">
      <Link
        to={{
          pathname: `/spending/${total.category ?? uncategorized}`,
          search: hideSearchParams(hide).toString(),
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
      header={`${summaryRangeDescription(range)}${showCurrency ? ` · ${spending.currency}` : ""}`}
      label="Spending by category"
    >
      {spending.categories.map((total) => (
        <CategoryRow
          key={total.category ?? uncategorized}
          total={total}
          currency={spending.currency}
          overall={overall}
          hide={hide}
        />
      ))}
    </ListSection>
  );
}

export function SpendingList({ hide, range }: { hide: string[]; range: SummaryRange }) {
  const spending = useCategorySpending(hide, range);

  if (spending.isPending) {
    return (
      <LoadingRegion label="Loading spending">
        <ListSkeleton header rows={5} leading="none" />
      </LoadingRegion>
    );
  }

  if (spending.isError) {
    return <ErrorState error={spending.error} onRetry={spending.refetch} />;
  }

  const { currencies } = spending.data;

  if (currencies.length === 0) {
    return <EmptyState title={`No spending ${summaryRangePhrase(range)}`} />;
  }

  return currencies.map((currency) => (
    <CurrencySpending
      key={currency.currency}
      spending={currency}
      hide={hide}
      range={range}
      showCurrency={currencies.length > 1}
    />
  ));
}
