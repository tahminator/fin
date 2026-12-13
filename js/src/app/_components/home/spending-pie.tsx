import { ChevronRightIcon } from "lucide-react";
import type { ComponentProps } from "react";
import { Link } from "react-router";
import type { To } from "react-router";
import { Pie, PieChart } from "recharts";

import type { ChartConfig } from "@/components/ui/chart";
import { ChartContainer, ChartTooltip, ChartTooltipContent } from "@/components/ui/chart";
import { formatMoney, formatSpendingCategory } from "@/lib/format";
import type { CurrencyCategorySpending } from "@/lib/types/api";
import { cn } from "@/lib/utils";

const sliceColors = ["var(--chart-1)", "var(--chart-3)", "var(--chart-4)", "var(--chart-5)"];

const otherColor = "var(--chart-2)";

const chartConfig = {} satisfies ChartConfig;

type TooltipAxes = NonNullable<ComponentProps<typeof ChartTooltip>["allowEscapeViewBox"]>;

const escapeBothAxes: TooltipAxes = Object.fromEntries(["x", "y"].map((axis) => [axis, true]));

const escapeVerticalOnly: TooltipAxes = Object.fromEntries(
  ["x", "y"].map((axis) => [axis, axis === "y"]),
);

const tooltipWrapperStyle = { zIndex: 100 };

export interface Slice {
  name: string;
  value: number;
  fill: string;
}

export function slices(spending: CurrencyCategorySpending | undefined): Slice[] {
  const categories = spending?.categories ?? [];
  const top = categories.slice(0, sliceColors.length).map((total, index) => ({
    name: formatSpendingCategory(total.category),
    value: Number(total.spent),
    fill: sliceColors[index] ?? otherColor,
  }));
  const rest = categories
    .slice(sliceColors.length)
    .reduce((sum, total) => sum + Number(total.spent), 0);

  return rest > 0 ? [...top, { name: "Other", value: rest, fill: otherColor }] : top;
}

interface SliceTooltipProps {
  name: string;
  amount: string;
  currency: string;
  fill: string;
}

function SliceTooltip({ name, amount, currency, fill }: SliceTooltipProps) {
  return (
    <div className="flex w-full items-center gap-2 whitespace-nowrap">
      <span className="size-2.5 shrink-0 rounded-[2px]" style={{ backgroundColor: fill }} />
      <span className="text-muted-foreground">{name}</span>
      <span className="ml-auto font-medium text-foreground tabular-nums">
        {formatMoney(amount, currency)}
      </span>
    </div>
  );
}

function sliceFormatter(data: Slice[], currency: string) {
  return function formatSlice(value: unknown, name: unknown) {
    return (
      <SliceTooltip
        name={String(name)}
        amount={Number(value).toFixed(2)}
        currency={currency}
        fill={data.find((slice) => slice.name === name)?.fill ?? otherColor}
      />
    );
  };
}

interface SpendingDonutProps {
  data: Slice[];
  currency: string;
  className?: string;
  keepTooltipInside?: boolean;
}

export function SpendingDonut({
  data,
  currency,
  className,
  keepTooltipInside = false,
}: SpendingDonutProps) {
  return (
    <ChartContainer config={chartConfig} className={cn("aspect-auto h-28 w-full", className)}>
      <PieChart>
        <ChartTooltip
          reverseDirection={escapeBothAxes}
          allowEscapeViewBox={keepTooltipInside ? escapeVerticalOnly : escapeBothAxes}
          wrapperStyle={tooltipWrapperStyle}
          content={<ChartTooltipContent hideLabel formatter={sliceFormatter(data, currency)} />}
        />
        <Pie
          data={data}
          dataKey="value"
          nameKey="name"
          innerRadius="58%"
          outerRadius="100%"
          strokeWidth={2}
          stroke="var(--card)"
          isAnimationActive={false}
        />
      </PieChart>
    </ChartContainer>
  );
}

interface SpendingPieProps {
  spending: CurrencyCategorySpending | undefined;
  currency: string;
  to: To;
}

export function SpendingPie({ spending, currency, to }: SpendingPieProps) {
  const data = slices(spending);
  const spent = data.reduce((sum, slice) => sum + slice.value, 0).toFixed(2);

  return (
    <div className="flex min-w-0 flex-col gap-2">
      <Link
        to={to}
        preventScrollReset
        aria-label="Spending by category"
        className="relative -m-2 rounded-2xl p-2 pr-6 tabular-nums transition-colors outline-none focus-visible:ring-4 focus-visible:ring-ring/35 active:bg-fill"
      >
        <ChevronRightIcon className="absolute top-1/2 right-1 size-4 -translate-y-1/2 text-muted-foreground" />
        <p className="type-footnote text-muted-foreground">Spending</p>
        <p className="truncate type-subheadline font-semibold">{formatMoney(spent, currency)}</p>
      </Link>
      {data.length === 0 ? null : <SpendingDonut data={data} currency={currency} />}
    </div>
  );
}
