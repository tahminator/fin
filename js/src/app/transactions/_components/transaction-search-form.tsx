import { SearchIcon } from "lucide-react";
import { useSearchParams } from "react-router";

import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { cleanAmount, transactionSearchKeys } from "@/lib/transaction-search";
import type { TransactionSearch } from "@/lib/transaction-search";

const amountPattern = String.raw`\$?[0-9,]+(\.[0-9]{1,2})?`;

interface FieldProps {
  id: keyof TransactionSearch;
  label: string;
  search: TransactionSearch;
  type: "date" | "text";
  placeholder?: string;
}

function Field({ id, label, search, type, placeholder }: FieldProps) {
  const amount = id === "minAmount" || id === "maxAmount";

  return (
    <div className="flex min-w-0 flex-col gap-1">
      <Label htmlFor={`search-${id}`} className="type-footnote text-muted-foreground">
        {label}
      </Label>
      <Input
        id={`search-${id}`}
        name={id}
        type={type}
        defaultValue={search[id]}
        placeholder={placeholder}
        inputMode={amount ? "decimal" : undefined}
        pattern={amount ? amountPattern : undefined}
      />
    </div>
  );
}

export function TransactionSearchForm({ search }: { search: TransactionSearch }) {
  const [searchParams, setSearchParams] = useSearchParams();

  const submit = (element: HTMLFormElement) => {
    const form = new FormData(element);
    const params = new URLSearchParams(searchParams);

    for (const key of transactionSearchKeys) {
      const raw = form.get(key);
      const value = typeof raw === "string" ? raw.trim() : "";
      const cleaned = key === "minAmount" || key === "maxAmount" ? cleanAmount(value) : value;

      if (cleaned === "") {
        params.delete(key);
      } else {
        params.set(key, cleaned);
      }
    }

    if (document.activeElement instanceof HTMLElement) {
      document.activeElement.blur();
    }

    setSearchParams(params, { replace: true });
  };

  return (
    <Card>
      <CardContent>
        <form
          key={searchParams.toString()}
          onSubmit={(event) => {
            event.preventDefault();
            submit(event.currentTarget);
          }}
          className="flex flex-col gap-3"
        >
          <div className="relative">
            <SearchIcon
              aria-hidden
              className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
            />
            <Input
              name="search"
              type="search"
              enterKeyHint="search"
              aria-label="Search by name, merchant or amount"
              placeholder="Name, merchant or $ amount"
              defaultValue={search.search}
              className="pl-9"
            />
          </div>
          <div className="grid grid-cols-2 gap-3">
            <Field id="from" label="From" type="date" search={search} />
            <Field id="to" label="To" type="date" search={search} />
            <Field id="minAmount" label="Min $" type="text" placeholder="0" search={search} />
            <Field id="maxAmount" label="Max $" type="text" placeholder="Any" search={search} />
          </div>
          <Button type="submit">Search</Button>
        </form>
      </CardContent>
    </Card>
  );
}
