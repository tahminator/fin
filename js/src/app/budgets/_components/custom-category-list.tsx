import { ChevronRightIcon, PlusIcon } from "lucide-react";

import { EditCustomCategoryDialog } from "@/app/budgets/_components/edit-custom-category-dialog";
import { NewCustomCategoryDialog } from "@/app/budgets/_components/new-custom-category-dialog";
import { ListRow, ListRowLabel, ListSection } from "@/components/list-section";
import { formatCategory } from "@/lib/format";
import { useCustomCategories } from "@/lib/queries/custom-categories";
import type { CustomCategory } from "@/lib/types/api";

function keywordSummary(category: CustomCategory): string {
  const keywords = category.keywords ?? [];
  const parent = `In ${formatCategory(category.parent)}`;

  if (keywords.length === 0) {
    return parent;
  }

  return `${parent} · ${keywords.join(", ")}`;
}

const rowButton =
  "flex min-h-13 w-full items-center gap-3 px-4 py-2 text-left outline-none focus-visible:bg-fill active:bg-fill";

export function CustomCategoryList() {
  const categories = useCustomCategories();

  if (!categories.isSuccess) {
    return null;
  }

  return (
    <ListSection
      header="Your categories"
      footer="Categories you make sit inside a bank category and count toward its budget too."
    >
      {categories.data.map((category) => (
        <ListRow key={category.id} className="p-0 not-first:before:left-4">
          <EditCustomCategoryDialog category={category}>
            <button type="button" className={rowButton}>
              <ListRowLabel title={category.name} subtitle={keywordSummary(category)} />
              <ChevronRightIcon aria-hidden className="size-4 shrink-0 text-muted-foreground" />
            </button>
          </EditCustomCategoryDialog>
        </ListRow>
      ))}
      <ListRow className="p-0 not-first:before:left-4">
        <NewCustomCategoryDialog>
          <button type="button" className={`${rowButton} text-primary`}>
            <PlusIcon aria-hidden className="size-5" />
            <span className="type-body">New category</span>
          </button>
        </NewCustomCategoryDialog>
      </ListRow>
    </ListSection>
  );
}
