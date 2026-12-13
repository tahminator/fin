import { Outlet, useSearchParams } from "react-router";
import { z } from "zod";

import { SpendingList } from "@/app/spending/_components/spending-list";
import { SpendingOverview } from "@/app/spending/_components/spending-overview";
import { DetailPanel } from "@/components/detail-panel";
import { useSummaryRange } from "@/lib/hooks/use-summary-range";

const hideSchema = z.array(z.uuid());

export function SpendingPage() {
  const [searchParams] = useSearchParams();
  const { range } = useSummaryRange();
  const parsed = hideSchema.safeParse(searchParams.getAll("hide"));
  const hide = parsed.success ? parsed.data : [];

  return (
    <>
      <DetailPanel title="Spending" backLabel="Home" backTo="/">
        <SpendingOverview hide={hide} />
        <SpendingList hide={hide} range={range} />
      </DetailPanel>
      <Outlet />
    </>
  );
}
