import type { ReactNode } from "react";

import { ListRow, ListSection } from "@/components/list-section";
import { Checkbox } from "@/components/ui/checkbox";
import type { OAuthScope } from "@/lib/types/api";

export type OptionalScope = Exclude<OAuthScope, "fin:read">;

const optionalScopes: { scope: OptionalScope; title: string; subtitle: string }[] = [
  {
    scope: "fin:sync",
    title: "Refresh data from your connected banks",
    subtitle: "At most once per bank every few minutes",
  },
  {
    scope: "fin:write",
    title: "Edit categories, budgets and subscriptions",
    subtitle: "Change a transaction’s category, create or edit budgets, mark subscriptions",
  },
];

function ScopeLabel({ title, subtitle }: { title: string; subtitle: ReactNode }) {
  return (
    <div className="min-w-0 flex-1 py-1">
      <div className="type-body">{title}</div>
      <div className="type-subheadline text-muted-foreground">{subtitle}</div>
    </div>
  );
}

interface ScopeListProps {
  requested: OAuthScope[];
  allowed: OptionalScope[];
  onAllowedChange: (scope: OptionalScope, allow: boolean) => void;
}

export function ScopeList({ requested, allowed, onAllowedChange }: ScopeListProps) {
  return (
    <ListSection header="This app will be able to">
      <ListRow>
        <Checkbox checked disabled aria-label="Read access is required" />
        <ScopeLabel title="Read your accounts, balances and transactions" subtitle="Required" />
      </ListRow>
      {optionalScopes
        .filter((option) => requested.includes(option.scope))
        .map((option) => (
          <ListRow key={option.scope}>
            <Checkbox
              id={`allow-${option.scope}`}
              checked={allowed.includes(option.scope)}
              onCheckedChange={(checked) => {
                onAllowedChange(option.scope, checked === true);
              }}
            />
            <label htmlFor={`allow-${option.scope}`} className="min-w-0 flex-1">
              <ScopeLabel title={option.title} subtitle={option.subtitle} />
            </label>
          </ListRow>
        ))}
    </ListSection>
  );
}
