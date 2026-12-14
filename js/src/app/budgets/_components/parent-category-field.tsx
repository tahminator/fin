import { SelectField } from "@/components/select-field";
import { SelectItem } from "@/components/ui/select";
import { spendingCategories } from "@/lib/categories";
import { formatCategory } from "@/lib/format";

export function ParentCategoryField({ defaultValue }: { defaultValue: string }) {
  return (
    <SelectField label="Counts under" name="parent" defaultValue={defaultValue}>
      {spendingCategories.map((category) => (
        <SelectItem key={category} value={category}>
          {formatCategory(category)}
        </SelectItem>
      ))}
    </SelectField>
  );
}
