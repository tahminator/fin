import { NetWorthTrend } from "@/app/_components/home/net-worth-trend";
import { RangePicker } from "@/components/range-picker";
import { Card, CardContent } from "@/components/ui/card";
import { Separator } from "@/components/ui/separator";
import { formatMoney } from "@/lib/format";
import { useSummaryRange } from "@/lib/hooks/use-summary-range";
import { useNetWorthHistory } from "@/lib/queries/summary";
import { summaryRanges } from "@/lib/summary-range";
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
        <div className="grid grid-cols-2 gap-3">
          <BalanceStat label="Assets" amount={balance.assets} currency={balance.currency} />
          <BalanceStat
            label="Liabilities"
            amount={balance.liabilities}
            currency={balance.currency}
          />
        </div>
        <Separator className="opacity-40" />
        <NetWorthTrend
          history={history}
          pending={historyPending}
          failed={historyFailed}
          range={range}
        />
        <RangePicker options={summaryRanges} range={range} onSelect={onRangeChange} />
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
