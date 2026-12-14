import { spendingCategories } from "@/lib/categories";
import { formText } from "@/lib/form-data";
import type { CustomCategoryBody } from "@/lib/types/api";

export function parseCustomCategory(form: FormData): CustomCategoryBody | Error {
  const name = formText(form, "name");
  const parentValue = formText(form, "parent");
  const parent = spendingCategories.find((category) => category === parentValue);

  if (name === "") {
    return new Error("Give the category a name.");
  }

  if (parent === undefined) {
    return new Error("Choose the category it counts under.");
  }

  const keywords = formText(form, "keywords")
    .split(",")
    .map((keyword) => keyword.trim())
    .filter((keyword) => keyword !== "");

  return { name, parent, keywords };
}
