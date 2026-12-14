import { periods } from "@/app/budgets/_components/budget-fields";
import { SelectField } from "@/components/select-field";
import { SelectItem } from "@/components/ui/select";
import { formatPeriod } from "@/lib/format";
import type { BudgetPeriod } from "@/lib/types/api";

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
