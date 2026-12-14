import { monthKey, monthOptions } from "@/app/budgets/_components/budget-months";
import { periodLabel } from "@/app/budgets/_components/budget-progress";
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectLabel,
  SelectSeparator,
  SelectTrigger,
} from "@/components/ui/select";
import type { Budget, BudgetPeriodSpending } from "@/lib/types/api";

const current = "current";

interface BudgetPeriodPickerProps {
  budget: Budget;
  history: BudgetPeriodSpending[];
  selected: number;
  onSelect: (index: number) => void;
}

export function BudgetPeriodPicker({
  budget,
  history,
  selected,
  onSelect,
}: BudgetPeriodPickerProps) {
  const years = monthOptions(history);
  const indexes = new Map(
    years.flatMap(({ months }) => months.map((month) => [month.key, month.index] as const)),
  );
  const periodsAgo = history.length - 1 - selected;
  const period = history[selected];
  const value = periodsAgo === 0 || period === undefined ? current : monthKey(period);

  return (
    <Select
      value={value}
      onValueChange={(next) => {
        onSelect(next === current ? history.length - 1 : (indexes.get(next) ?? selected));
      }}
    >
      <SelectTrigger
        aria-label="Choose a period"
        className="h-8 w-auto min-w-0 justify-center bg-transparent px-2 type-subheadline text-muted-foreground"
      >
        <span className="truncate">{periodLabel(budget, periodsAgo)}</span>
      </SelectTrigger>
      <SelectContent align="center" className="max-h-80">
        <SelectItem value={current}>
          {budget.period === "weekly" ? "This week" : "This month"}
        </SelectItem>
        {years.map(({ year, months }) => (
          <SelectGroup key={year}>
            <SelectSeparator />
            <SelectLabel>{year}</SelectLabel>
            {months.map((month) => (
              <SelectItem key={month.key} value={month.key}>
                {month.label}
              </SelectItem>
            ))}
          </SelectGroup>
        ))}
      </SelectContent>
    </Select>
  );
}
