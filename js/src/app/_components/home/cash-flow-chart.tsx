import type { LucideIcon } from "lucide-react";
import { ArrowDownIcon, ArrowUpIcon } from "lucide-react";
import { Area, AreaChart, CartesianGrid, XAxis, YAxis } from "recharts";

import type { ChartConfig } from "@/components/ui/chart";
import { ChartContainer, ChartTooltip, ChartTooltipContent } from "@/components/ui/chart";
import { formatDate, formatMoney, formatShortDate } from "@/lib/format";
import type { CurrencyCashFlow } from "@/lib/types/api";
import { cn } from "@/lib/utils";

const chartConfig = {
  in: {
    label: "In",
    color: "var(--success)",
  },
  out: {
    label: "Out",
    color: "var(--chart-2)",
  },
} satisfies ChartConfig;

const compactFormatter = new Intl.NumberFormat(undefined, {
  notation: "compact",
  maximumFractionDigits: 1,
});

function total(amounts: string[]): string {
  return amounts.reduce((sum, amount) => sum + Number(amount), 0).toFixed(2);
}

interface FlowTotalProps {
  icon: LucideIcon;
  label: string;
  amount: string;
  currency: string;
  className: string;
}

function FlowTotal({ icon: Icon, label, amount, currency, className }: FlowTotalProps) {
  return (
    <p
      className={cn(
        "flex min-w-0 items-center type-footnote font-semibold sm:gap-0.5 sm:type-subheadline",
        className,
      )}
    >
      <Icon aria-hidden className="size-3 shrink-0 sm:size-4" />
      <span className="sr-only">{label} </span>
      <span className="truncate">{formatMoney(amount, currency)}</span>
    </p>
  );
}

interface CashFlowChartProps {
  flow: CurrencyCashFlow | undefined;
  currency: string;
  className?: string;
}

export function CashFlowChart({ flow, currency, className }: CashFlowChartProps) {
  const days = flow?.days ?? [];
  const data = days.map((day) => ({
    date: day.date,
    in: Number(day.in),
    out: Number(day.out),
  }));

  return (
    <div className={cn("flex min-w-0 flex-col gap-2", className)}>
      <div className="tabular-nums">
        <p className="type-footnote text-muted-foreground">Cash flow</p>
        <div className="flex flex-wrap gap-x-2 sm:gap-x-3">
          <FlowTotal
            icon={ArrowUpIcon}
            label="In"
            amount={total(days.map((day) => day.in))}
            currency={currency}
            className="text-success"
          />
          <FlowTotal
            icon={ArrowDownIcon}
            label="Out"
            amount={total(days.map((day) => day.out))}
            currency={currency}
            className="text-chart-2"
          />
        </div>
      </div>
      {data.length < 2 ? null : (
        <ChartContainer config={chartConfig} className="aspect-auto h-28 w-full">
          <AreaChart data={data} margin={{ top: 6, left: 0, right: 0, bottom: 6 }}>
            <CartesianGrid vertical={false} />
            <XAxis dataKey="date" hide />
            <YAxis
              tickLine={false}
              axisLine={false}
              width={32}
              tickCount={3}
              interval={0}
              tickMargin={2}
              domain={[0, "auto"]}
              tickFormatter={(value: number) => compactFormatter.format(value)}
              className="type-caption2"
            />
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
        <p className="flex justify-between pl-8 type-caption2 text-muted-foreground">
          <span>{formatShortDate(data[0]?.date ?? "")}</span>
          <span>{formatShortDate(data.at(-1)?.date ?? "")}</span>
        </p>
      )}
    </div>
  );
}
