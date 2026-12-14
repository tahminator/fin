import { Bar, BarChart, Rectangle, ReferenceLine, XAxis, YAxis } from "recharts";
import type { BarShapeProps } from "recharts";

import { shortPeriodLabel } from "@/app/budgets/_components/budget-progress";
import { Card, CardContent } from "@/components/ui/card";
import type { ChartConfig } from "@/components/ui/chart";
import { ChartContainer, ChartTooltip, ChartTooltipContent } from "@/components/ui/chart";
import { formatMoney } from "@/lib/format";
import type { Budget, BudgetPeriodSpending } from "@/lib/types/api";

const visiblePeriods = 12;

const chartConfig = {
  spent: {
    label: "Spent",
    color: "var(--chart-1)",
  },
} satisfies ChartConfig;

const compactFormatter = new Intl.NumberFormat(undefined, {
  notation: "compact",
  maximumFractionDigits: 1,
});

interface HistoryPoint {
  index: number;
  label: string;
  tooltip: string;
  spent: number;
  fill: string;
  fillOpacity: number;
}

function isHistoryPoint(value: unknown): value is HistoryPoint {
  return typeof value === "object" && value !== null && "fill" in value && "fillOpacity" in value;
}

function HistoryBar(props: BarShapeProps) {
  const point: unknown = props.payload;

  if (!isHistoryPoint(point)) {
    return <Rectangle {...props} />;
  }

  return <Rectangle {...props} fill={point.fill} fillOpacity={point.fillOpacity} />;
}

function historyPoints(
  budget: Budget,
  history: BudgetPeriodSpending[],
  selected: number,
): HistoryPoint[] {
  const [start, end] = visibleWindow(history.length, selected);

  return history.slice(start, end).map((period, offset) => {
    const label = shortPeriodLabel(budget, period);

    return {
      index: start + offset,
      label,
      tooltip: period.over ? `${label} · over budget` : label,
      spent: Number(period.spent),
      fill: period.over ? "var(--destructive)" : "var(--color-spent)",
      fillOpacity: start + offset === selected ? 1 : 0.35,
    };
  });
}

function visibleWindow(length: number, selected: number): [number, number] {
  const end = Math.max(Math.min(length, visiblePeriods), selected + 1);

  return [Math.max(0, end - visiblePeriods), end];
}

function overSummary(budget: Budget, history: BudgetPeriodSpending[]): string {
  const unit = budget.period === "weekly" ? "week" : "month";
  const over = history.filter((period) => period.over).length;
  const average = history.reduce((sum, period) => sum + Number(period.spent), 0) / history.length;
  const averageLabel = `Average ${formatMoney(average.toFixed(2), budget.currency)} a ${unit}`;

  if (history.length < 2) {
    return averageLabel;
  }

  if (over === 0) {
    return `${averageLabel} · never over budget`;
  }

  return `${averageLabel} · over budget ${over} of ${history.length} ${unit}s`;
}

interface BudgetHistoryChartProps {
  budget: Budget;
  history: BudgetPeriodSpending[];
  selected: number;
  onSelect: (index: number) => void;
}

export function BudgetHistoryChart({
  budget,
  history,
  selected,
  onSelect,
}: BudgetHistoryChartProps) {
  const data = historyPoints(budget, history, selected);
  const unit = budget.period === "weekly" ? "weeks" : "months";

  return (
    <Card>
      <CardContent className="flex flex-col gap-2">
        <p className="type-footnote text-muted-foreground">
          {data.length === 1 ? "History" : `Last ${data.length} ${unit}`}
        </p>
        <ChartContainer
          config={chartConfig}
          className="aspect-auto h-32 w-full [&_.recharts-surface]:outline-none"
        >
          <BarChart data={data} margin={{ top: 6, left: 0, right: 0, bottom: 0 }} barGap={2}>
            <XAxis dataKey="tooltip" hide />
            <YAxis
              tickLine={false}
              axisLine={false}
              width={32}
              tickCount={3}
              tickMargin={2}
              domain={[0, (max: number) => Math.max(max, Number(budget.amount))]}
              tickFormatter={(value: number) => compactFormatter.format(value)}
              className="type-caption2"
            />
            <ChartTooltip
              cursor={false}
              content={
                <ChartTooltipContent
                  hideIndicator
                  formatter={(value) =>
                    `${formatMoney(Number(value).toFixed(2), budget.currency)} spent`
                  }
                />
              }
            />
            <ReferenceLine
              y={Number(budget.amount)}
              stroke="var(--muted-foreground)"
              strokeDasharray="4 4"
              ifOverflow="extendDomain"
            />
            <Bar
              dataKey="spent"
              radius={[4, 4, 0, 0]}
              maxBarSize={24}
              minPointSize={2}
              className="cursor-pointer"
              shape={HistoryBar}
              onClick={(_entry, offset) => {
                const point = data[offset];

                if (point !== undefined) {
                  onSelect(point.index);
                }
              }}
            />
          </BarChart>
        </ChartContainer>
        <p className="flex justify-between pl-8 type-caption2 text-muted-foreground">
          <span>{data[0]?.label}</span>
          <span>{data.length > 1 ? data.at(-1)?.label : null}</span>
        </p>
        <p className="type-footnote text-muted-foreground tabular-nums">
          {overSummary(budget, history)}. Dashed line is your{" "}
          {formatMoney(budget.amount, budget.currency)} budget.
        </p>
      </CardContent>
    </Card>
  );
}
