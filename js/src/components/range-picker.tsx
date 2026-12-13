import { Link, useLocation } from "react-router";

import { cn } from "@/lib/utils";

interface RangeOption {
  value: string;
  label: string;
  description: string;
}

interface RangePickerProps {
  options: readonly RangeOption[];
  range: string;
}

export function RangePicker({ options, range }: RangePickerProps) {
  const location = useLocation();

  return (
    <nav aria-label="Time range" className="flex gap-1">
      {options.map((option) => {
        const active = option.value === range;

        return (
          <Link
            key={option.value}
            to={{
              pathname: location.pathname,
              search: new URLSearchParams({ range: option.value }).toString(),
            }}
            replace
            preventScrollReset
            aria-current={active ? "page" : undefined}
            aria-label={option.description}
            className={cn(
              "flex h-8 flex-1 items-center justify-center rounded-full type-footnote font-semibold transition-colors outline-none focus-visible:ring-4 focus-visible:ring-ring/35",
              active ? "bg-fill text-foreground" : "text-muted-foreground active:bg-fill",
            )}
          >
            {option.label}
          </Link>
        );
      })}
    </nav>
  );
}
