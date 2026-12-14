import { Area, AreaChart, ReferenceLine, XAxis, YAxis } from "recharts";

import type { ChartConfig } from "@/components/ui/chart";
import { ChartContainer, ChartTooltip, ChartTooltipContent } from "@/components/ui/chart";
import { formatDate, formatMoney } from "@/lib/format";
import type { ChangeTone } from "@/lib/format";
import type { CurrencyNetWorth } from "@/lib/types/api";

const toneColors = {
  up: "var(--success)",
  down: "var(--destructive)",
  flat: "var(--chart-2)",
} as const satisfies Record<ChangeTone, string>;

interface NetWorthChartProps {
  history: CurrencyNetWorth;
  tone: ChangeTone;
}

export function NetWorthChart({ history, tone }: NetWorthChartProps) {
  const chartConfig = {
    net: { label: "Net worth", color: toneColors[tone] },
  } satisfies ChartConfig;
  const data = history.days.map((point) => ({ date: point.date, net: Number(point.net) }));
  const startValue = data[0]?.net;

  return (
    <ChartContainer config={chartConfig} className="aspect-auto h-52 w-full">
      <AreaChart data={data} margin={{ top: 8, bottom: 8, left: 0, right: 0 }}>
        <XAxis dataKey="date" hide />
        <YAxis
          hide
          domain={[
            (dataMin: number) => dataMin - Math.max(Math.abs(dataMin) * 0.002, 1),
            (dataMax: number) => dataMax + Math.max(Math.abs(dataMax) * 0.002, 1),
          ]}
        />
        {startValue === undefined ? null : (
          <ReferenceLine
            y={startValue}
            stroke="var(--muted-foreground)"
            strokeDasharray="2 4"
            strokeOpacity={0.6}
          />
        )}
        <ChartTooltip
          cursor={{ stroke: "var(--muted-foreground)", strokeWidth: 1 }}
          content={
            <ChartTooltipContent
              hideIndicator
              labelFormatter={(label) => formatDate(String(label))}
              formatter={(value) => formatMoney(Number(value).toFixed(2), history.currency)}
            />
          }
        />
        <Area
          dataKey="net"
          type="linear"
          stroke="var(--color-net)"
          fill="var(--color-net)"
          fillOpacity={0.12}
          strokeWidth={2}
          dot={false}
          isAnimationActive={false}
        />
      </AreaChart>
    </ChartContainer>
  );
}
