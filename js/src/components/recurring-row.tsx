import { ListRow, ListRowLabel } from "@/components/list-section";
import { formatMoney, formatShortDate, formatSignedMoney } from "@/lib/format";
import { formatCadence, recurringCurrency } from "@/lib/recurring";
import type { RecurringSeries } from "@/lib/types/api";

function amountLabel(series: RecurringSeries): string {
  const currency = recurringCurrency(series);

  if (series.direction === "inflow") {
    return formatSignedMoney(series.typicalAmount, currency);
  }

  return formatMoney(series.typicalAmount.replace(/^-/u, ""), currency);
}

export function RecurringRow({ series, lapsed }: { series: RecurringSeries; lapsed: boolean }) {
  const when = lapsed
    ? `last ${formatShortDate(series.lastSeen)}`
    : `next ${formatShortDate(series.nextExpected)}`;

  return (
    <ListRow className="not-first:before:left-4">
      <ListRowLabel
        title={series.merchant}
        subtitle={`${formatCadence(series.cadence)} · ${when}`}
      />
      <p className="shrink-0 type-body tabular-nums">{amountLabel(series)}</p>
    </ListRow>
  );
}
