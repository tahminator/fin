import { ChevronRightIcon } from "lucide-react";
import { Link } from "react-router";
import type { To } from "react-router";
import { Pie, PieChart } from "recharts";

import type { ChartConfig } from "@/components/ui/chart";
import { ChartContainer } from "@/components/ui/chart";
import { formatMoney, formatSpendingCategory } from "@/lib/format";
import type { CurrencyCategorySpending } from "@/lib/types/api";

const sliceColors = ["var(--chart-1)", "var(--chart-3)", "var(--chart-4)", "var(--chart-5)"];

const otherColor = "var(--chart-2)";

const chartConfig = {} satisfies ChartConfig;

interface Slice {
  name: string;
  value: number;
  fill: string;
}

function slices(spending: CurrencyCategorySpending | undefined): Slice[] {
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

interface SpendingPieProps {
  spending: CurrencyCategorySpending | undefined;
  currency: string;
  to: To;
}

export function SpendingPie({ spending, currency, to }: SpendingPieProps) {
  const data = slices(spending);
  const spent = data.reduce((sum, slice) => sum + slice.value, 0).toFixed(2);

  return (
    <Link
      to={to}
      preventScrollReset
      aria-label="Spending by category"
      className="relative -m-2 flex min-w-0 flex-col gap-2 rounded-2xl p-2 transition-colors outline-none focus-visible:ring-4 focus-visible:ring-ring/35 active:bg-fill"
    >
      <ChevronRightIcon className="absolute top-2 right-1 size-4 text-muted-foreground" />
      <div className="pr-4 tabular-nums">
        <p className="type-footnote text-muted-foreground">Spending</p>
        <p className="truncate type-subheadline font-semibold">{formatMoney(spent, currency)}</p>
        <p className="truncate type-caption2 text-muted-foreground">
          {data.length === 0 ? "No spending" : `Top: ${data[0]?.name ?? ""}`}
        </p>
      </div>
      {data.length === 0 ? null : (
        <ChartContainer config={chartConfig} className="aspect-auto h-28 w-full">
          <PieChart>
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
      )}
    </Link>
  );
}
