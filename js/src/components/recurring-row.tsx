import { ListRow, ListRowLabel } from "@/components/list-section";
import { formatMoney, formatSignedMoney } from "@/lib/format";
import { recurringCurrency, recurringSubtitle } from "@/lib/recurring";
import type { RecurringSeries } from "@/lib/types/api";

function amountLabel(series: RecurringSeries): string {
  const currency = recurringCurrency(series);

  if (series.direction === "inflow") {
    return formatSignedMoney(series.typicalAmount, currency);
  }

  return formatMoney(series.typicalAmount.replace(/^-/u, ""), currency);
}

interface RecurringRowProps {
  series: RecurringSeries;
  now: number;
  lapsed?: boolean;
}

export function RecurringRow({ series, now, lapsed = false }: RecurringRowProps) {
  return (
    <ListRow className="not-first:before:left-4">
      <ListRowLabel title={series.merchant} subtitle={recurringSubtitle(series, now, lapsed)} />
      <p className="shrink-0 type-body tabular-nums">{amountLabel(series)}</p>
    </ListRow>
  );
}
