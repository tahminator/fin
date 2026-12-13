import { Outlet, useSearchParams } from "react-router";
import { z } from "zod";

import { useSummaryRange } from "@/app/_hooks/use-summary-range";
import { SpendingList } from "@/app/spending/_components/spending-list";
import { DetailPanel } from "@/components/detail-panel";

const hideSchema = z.array(z.uuid());

export function SpendingPage() {
  const [searchParams] = useSearchParams();
  const range = useSummaryRange();
  const hide = hideSchema.safeParse(searchParams.getAll("hide"));

  return (
    <>
      <DetailPanel
        title="Spending"
        backLabel="Home"
        backTo={{ pathname: "/", search: new URLSearchParams({ range }).toString() }}
      >
        <SpendingList hide={hide.success ? hide.data : []} range={range} />
      </DetailPanel>
      <Outlet />
    </>
  );
}
