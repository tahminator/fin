import { Area, AreaChart, XAxis } from "recharts";

import type { ChartConfig } from "@/components/ui/chart";
import { ChartContainer, ChartTooltip, ChartTooltipContent } from "@/components/ui/chart";
import { formatDate, formatMoney, formatShortDate } from "@/lib/format";
import type { CurrencyCashFlow } from "@/lib/types/api";

const chartConfig = {
  in: {
    label: "In",
    color: "var(--chart-1)",
  },
  out: {
    label: "Out",
    color: "var(--chart-2)",
  },
} satisfies ChartConfig;

function total(amounts: string[]): string {
  return amounts.reduce((sum, amount) => sum + Number(amount), 0).toFixed(2);
}

export function CashFlowChart({
  flow,
  currency,
}: {
  flow: CurrencyCashFlow | undefined;
  currency: string;
}) {
  const days = flow?.days ?? [];
  const data = days.map((day) => ({
    date: day.date,
    in: Number(day.in),
    out: Number(day.out),
  }));

  return (
    <div className="flex min-w-0 flex-col gap-2">
      <div className="tabular-nums">
        <p className="type-footnote text-muted-foreground">Cash flow</p>
        <p className="truncate type-subheadline font-semibold text-chart-1">
          In {formatMoney(total(days.map((day) => day.in)), currency)}
        </p>
        <p className="truncate type-subheadline font-semibold text-chart-2">
          Out {formatMoney(total(days.map((day) => day.out)), currency)}
        </p>
      </div>
      {data.length < 2 ? null : (
        <ChartContainer config={chartConfig} className="aspect-auto h-28 w-full">
          <AreaChart data={data} margin={{ top: 4, left: 0, right: 0, bottom: 0 }}>
            <XAxis dataKey="date" hide />
            <ChartTooltip
              content={
                <ChartTooltipContent labelFormatter={(label) => formatDate(String(label))} />
              }
            />
            <Area
              dataKey="in"
              type="monotone"
              stroke="var(--color-in)"
              fill="var(--color-in)"
              fillOpacity={0.15}
              strokeWidth={2}
              dot={false}
            />
            <Area
              dataKey="out"
              type="monotone"
              stroke="var(--color-out)"
              fill="var(--color-out)"
              fillOpacity={0.15}
              strokeWidth={2}
              dot={false}
            />
          </AreaChart>
        </ChartContainer>
      )}
      {data.length < 2 ? null : (
        <p className="flex justify-between type-caption2 text-muted-foreground">
          <span>{formatShortDate(data[0]?.date ?? "")}</span>
          <span>{formatShortDate(data.at(-1)?.date ?? "")}</span>
        </p>
      )}
    </div>
  );
}
