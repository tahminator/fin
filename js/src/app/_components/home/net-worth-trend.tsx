import { NetWorthChart } from "@/app/_components/home/net-worth-chart";
import { ChangeLabel } from "@/components/change-label";
import { Skeleton } from "@/components/ui/skeleton";
import { changeTone } from "@/lib/format";
import { summaryRangeDescription } from "@/lib/summary-range";
import type { SummaryRange } from "@/lib/summary-range";
import type { CurrencyNetWorth } from "@/lib/types/api";

function historyChange(history: CurrencyNetWorth) {
  const first = history.days.at(0);
  const last = history.days.at(-1);

  if (first === undefined || last === undefined || history.days.length < 2) {
    return null;
  }

  const start = Number(first.net);
  const change = Number(last.net) - start;

  return {
    change: change.toFixed(2),
    changePercent: start === 0 ? null : ((change / Math.abs(start)) * 100).toFixed(2),
  };
}

interface NetWorthTrendProps {
  history: CurrencyNetWorth | undefined;
  pending: boolean;
  failed: boolean;
  range: SummaryRange;
}

function TrendNote({ children }: { children: string }) {
  return (
    <p className="flex h-24 items-center justify-center rounded-2xl bg-secondary px-6 text-center type-footnote text-muted-foreground">
      {children}
    </p>
  );
}

export function NetWorthTrend({ history, pending, failed, range }: NetWorthTrendProps) {
  if (pending) {
    return <Skeleton className="h-52 w-full rounded-2xl" />;
  }

  if (failed) {
    return <TrendNote>Couldn&apos;t load your net worth history.</TrendNote>;
  }

  const change = history === undefined ? null : historyChange(history);

  if (history === undefined || change === null) {
    return (
      <TrendNote>Your net worth chart fills in as fin records your balances each day.</TrendNote>
    );
  }

  return (
    <div className="flex flex-col gap-2">
      <ChangeLabel
        change={change.change}
        changePercent={change.changePercent}
        currency={history.currency}
        suffix={summaryRangeDescription(range)}
        className="type-subheadline"
      />
      <NetWorthChart history={history} tone={changeTone(change.change)} />
    </div>
  );
}
