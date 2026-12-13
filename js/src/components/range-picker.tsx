import { Link, useLocation } from "react-router";

import { cn } from "@/lib/utils";

interface RangeOption<Value extends string> {
  value: Value;
  label: string;
  description: string;
}

interface RangePickerProps<Value extends string> {
  options: readonly RangeOption<Value>[];
  range: Value;
  onSelect?: (range: Value) => void;
}

function optionClassName(active: boolean): string {
  return cn(
    "flex h-8 flex-1 items-center justify-center rounded-full type-footnote font-semibold transition-colors outline-none focus-visible:ring-4 focus-visible:ring-ring/35",
    active ? "bg-fill text-foreground" : "text-muted-foreground active:bg-fill",
  );
}

export function RangePicker<Value extends string>({
  options,
  range,
  onSelect,
}: RangePickerProps<Value>) {
  const location = useLocation();

  return (
    <nav aria-label="Time range" className="flex gap-1">
      {options.map((option) => {
        const active = option.value === range;

        return onSelect === undefined ? (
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
            className={optionClassName(active)}
          >
            {option.label}
          </Link>
        ) : (
          <button
            key={option.value}
            type="button"
            aria-pressed={active}
            aria-label={option.description}
            className={optionClassName(active)}
            onClick={() => {
              onSelect(option.value);
            }}
          >
            {option.label}
          </button>
        );
      })}
    </nav>
  );
}
