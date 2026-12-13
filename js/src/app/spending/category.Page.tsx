import { Outlet, useParams, useSearchParams } from "react-router";
import { z } from "zod";

import { useSummaryRange } from "@/app/_hooks/use-summary-range";
import { CategoryTotals } from "@/app/spending/_components/category-totals";
import { CategoryTransactions } from "@/app/spending/_components/category-transactions";
import { DetailPanel } from "@/components/detail-panel";
import { EmptyState } from "@/components/empty-state";
import { formatSpendingCategory } from "@/lib/format";
import { useDetailTitle } from "@/lib/hooks/use-detail-title";
import { hideSearchParams } from "@/lib/search-params";

const categorySchema = z.object({
  category: z.string().regex(/^[A-Z_]+$/u),
  hide: z.array(z.uuid()).default([]),
});

export function CategoryPage() {
  const params = useParams();
  const [searchParams] = useSearchParams();
  const range = useSummaryRange();
  const search = categorySchema.safeParse({
    category: params["category"],
    hide: searchParams.getAll("hide"),
  });
  const title = useDetailTitle(
    search.success ? formatSpendingCategory(search.data.category) : "Category",
  );

  return (
    <>
      <DetailPanel
        title={title}
        backLabel="Spending"
        backTo={{
          pathname: "/spending",
          search: hideSearchParams(search.success ? search.data.hide : [], range).toString(),
        }}
      >
        {search.success ? (
          <>
            <CategoryTotals category={search.data.category} hide={search.data.hide} range={range} />
            <CategoryTransactions category={search.data.category} hide={search.data.hide} />
          </>
        ) : (
          <EmptyState title="Unknown category" />
        )}
      </DetailPanel>
      <Outlet />
    </>
  );
}
