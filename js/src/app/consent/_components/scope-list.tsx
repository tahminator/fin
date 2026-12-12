import { ListRow, ListSection } from "@/components/list-section";
import { Checkbox } from "@/components/ui/checkbox";
import type { OAuthScope } from "@/lib/types/api";

type OptionalScope = Exclude<OAuthScope, "fin:read">;

const optionalScopes: Record<OptionalScope, { title: string; subtitle: string }> = {
  "fin:sync": {
    title: "Refresh data from your connected banks",
    subtitle: "At most once per bank every few minutes",
  },
  "fin:budgets": {
    title: "Create, change and delete your budgets",
    subtitle: "Nothing else in fin",
  },
};

export function isOptionalScope(scope: OAuthScope): scope is OptionalScope {
  return scope !== "fin:read";
}

function ScopeLabel({ title, subtitle }: { title: string; subtitle: string }) {
  return (
    <div className="min-w-0 flex-1 py-1">
      <div className="type-body">{title}</div>
      <div className="type-subheadline text-muted-foreground">{subtitle}</div>
    </div>
  );
}

interface ScopeListProps {
  requested: OptionalScope[];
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
      {requested.map((scope) => (
        <ListRow key={scope}>
          <Checkbox
            id={`allow-${scope}`}
            checked={allowed.includes(scope)}
            onCheckedChange={(checked) => {
              onAllowedChange(scope, checked === true);
            }}
          />
          <label htmlFor={`allow-${scope}`} className="min-w-0 flex-1">
            <ScopeLabel {...optionalScopes[scope]} />
          </label>
        </ListRow>
      ))}
    </ListSection>
  );
}
