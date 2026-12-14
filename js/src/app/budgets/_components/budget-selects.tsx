import { PlusIcon } from "lucide-react";
import { useId, useState } from "react";

import { allSpending, categories, customPrefix } from "@/app/budgets/_components/budget-fields";
import { NewCustomCategoryDialog } from "@/app/budgets/_components/new-custom-category-dialog";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectLabel,
  SelectSeparator,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { formatCategory } from "@/lib/format";
import { useCustomCategories } from "@/lib/queries/custom-categories";

export function CategoryField({ defaultValue }: { defaultValue: string }) {
  const id = useId();
  const [value, setValue] = useState(defaultValue);
  const custom = useCustomCategories();
  const customCategories = custom.data ?? [];

  return (
    <div className="flex flex-col gap-2">
      <div className="flex items-center justify-between gap-2">
        <Label htmlFor={id}>Category</Label>
        <NewCustomCategoryDialog
          onCreated={(category) => {
            setValue(`${customPrefix}${category.id}`);
          }}
        >
          <Button type="button" variant="link" size="xs" className="h-auto px-0">
            <PlusIcon />
            New category
          </Button>
        </NewCustomCategoryDialog>
      </div>
      <Select name="category" value={value} onValueChange={setValue}>
        <SelectTrigger id={id}>
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value={allSpending}>{formatCategory(null)}</SelectItem>
          {customCategories.length === 0 ? null : (
            <>
              <SelectSeparator />
              <SelectGroup>
                <SelectLabel>Your categories</SelectLabel>
                {customCategories.map((category) => (
                  <SelectItem key={category.id} value={`${customPrefix}${category.id}`}>
                    {category.name}
                  </SelectItem>
                ))}
              </SelectGroup>
            </>
          )}
          <SelectSeparator />
          <SelectGroup>
            <SelectLabel>Bank categories</SelectLabel>
            {categories.map((category) => (
              <SelectItem key={category} value={category}>
                {formatCategory(category)}
              </SelectItem>
            ))}
          </SelectGroup>
        </SelectContent>
      </Select>
    </div>
  );
}
