import { ChevronRightIcon } from "lucide-react";
import { Link } from "react-router";

import { ListRow, ListRowLabel, ListSection } from "@/components/list-section";
import { RecurringRow } from "@/components/recurring-row";
import { useNow } from "@/lib/hooks/use-now";
import { useRecurring } from "@/lib/queries/recurring";
import { groupRecurring } from "@/lib/recurring";

const upcomingCount = 3;

export function UpcomingRecurring() {
  const recurring = useRecurring();
  const now = useNow();

  if (!recurring.isSuccess || recurring.data.length === 0) {
    return null;
  }

  const upcoming = groupRecurring(recurring.data, now).bills.slice(0, upcomingCount);

  return (
    <ListSection header="Upcoming" label="Upcoming bills and subscriptions">
      {upcoming.map((series) => (
        <RecurringRow
          key={`${series.direction}:${series.currency}:${series.merchant}`}
          series={series}
          lapsed={false}
        />
      ))}
      <ListRow className="p-0 not-first:before:left-4">
        <Link
          to="/recurring"
          className="flex min-h-13 w-full items-center gap-3 px-4 py-2 outline-none focus-visible:bg-accent active:bg-fill"
        >
          <ListRowLabel title="See all recurring" />
          <ChevronRightIcon aria-hidden="true" className="size-4 shrink-0 text-muted-foreground" />
        </Link>
      </ListRow>
    </ListSection>
  );
}
