import { allSpending, categories, periods } from "@/app/budgets/_components/budget-fields";
import { SelectField } from "@/components/select-field";
import { SelectItem, SelectSeparator } from "@/components/ui/select";
import { formatCategory, formatPeriod } from "@/lib/format";
import type { BudgetCategory, BudgetPeriod } from "@/lib/types/api";

export function CategoryField({ defaultValue }: { defaultValue: BudgetCategory | null }) {
  return (
    <SelectField label="Category" name="category" defaultValue={defaultValue ?? allSpending}>
      <SelectItem value={allSpending}>{formatCategory(null)}</SelectItem>
      <SelectSeparator />
      {categories.map((category) => (
        <SelectItem key={category} value={category}>
          {formatCategory(category)}
        </SelectItem>
      ))}
    </SelectField>
  );
}

export function PeriodField({ defaultValue }: { defaultValue: BudgetPeriod }) {
  return (
    <SelectField label="Period" name="period" defaultValue={defaultValue}>
      {periods.map((period) => (
        <SelectItem key={period} value={period}>
          {formatPeriod(period)}
        </SelectItem>
      ))}
    </SelectField>
  );
}
