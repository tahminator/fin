import { NetWorthChart } from "@/app/_components/home/net-worth-chart";
import { ChangeLabel } from "@/components/change-label";
import { RangePicker } from "@/components/range-picker";
import { Card, CardContent } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { changeTone, formatMoney } from "@/lib/format";
import { useSummaryRange } from "@/lib/hooks/use-summary-range";
import { useNetWorthHistory } from "@/lib/queries/summary";
import { summaryRangeDescription, summaryRanges } from "@/lib/summary-range";
import type { SummaryRange } from "@/lib/summary-range";
import type { CurrencyBalance, CurrencyNetWorth, Summary } from "@/lib/types/api";

function BalanceStat({
  label,
  amount,
  currency,
}: {
  label: string;
  amount: string;
  currency: string;
}) {
  return (
    <div className="rounded-2xl bg-secondary px-3 py-2">
      <p className="type-footnote text-muted-foreground">{label}</p>
      <p className="truncate type-headline tabular-nums">{formatMoney(amount, currency)}</p>
    </div>
  );
}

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

function NetWorthTrend({ history, pending, failed, range }: NetWorthTrendProps) {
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

interface CurrencyCardProps {
  balance: CurrencyBalance;
  history: CurrencyNetWorth | undefined;
  historyPending: boolean;
  historyFailed: boolean;
  range: SummaryRange;
  onRangeChange: (range: SummaryRange) => void;
}

function CurrencyCard({
  balance,
  history,
  historyPending,
  historyFailed,
  range,
  onRangeChange,
}: CurrencyCardProps) {
  return (
    <Card>
      <CardContent className="flex flex-col gap-4">
        <div>
          <p className="type-subheadline text-muted-foreground">Net worth · {balance.currency}</p>
          <p className="truncate type-large-title font-bold tabular-nums">
            {formatMoney(balance.net, balance.currency)}
          </p>
        </div>
        <NetWorthTrend
          history={history}
          pending={historyPending}
          failed={historyFailed}
          range={range}
        />
        <RangePicker options={summaryRanges} range={range} onSelect={onRangeChange} />
        <div className="grid grid-cols-2 gap-3">
          <BalanceStat label="Assets" amount={balance.assets} currency={balance.currency} />
          <BalanceStat
            label="Liabilities"
            amount={balance.liabilities}
            currency={balance.currency}
          />
        </div>
      </CardContent>
    </Card>
  );
}

export function BalanceSummary({ summary, hide }: { summary: Summary; hide: string[] }) {
  const { range, setRange } = useSummaryRange();
  const history = useNetWorthHistory(hide, range);

  return (
    <section className="flex flex-col gap-3">
      {summary.balances.map((balance) => (
        <CurrencyCard
          key={balance.currency}
          balance={balance}
          history={history.data?.currencies.find((entry) => entry.currency === balance.currency)}
          historyPending={history.isPending}
          historyFailed={history.isError}
          range={range}
          onRangeChange={setRange}
        />
      ))}
    </section>
  );
}
