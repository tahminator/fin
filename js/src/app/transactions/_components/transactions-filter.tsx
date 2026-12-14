import { ListFilterIcon } from "lucide-react";
import { useSearchParams } from "react-router";

import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { useAllCashAccounts } from "@/lib/queries/accounts";
import type { Account } from "@/lib/types/api";

interface ConnectionGroup {
  connectionId: string;
  institutionName: string;
  accounts: Account[];
}

function groupByConnection(accounts: Account[]): ConnectionGroup[] {
  const groups = new Map<string, ConnectionGroup>();

  for (const account of accounts) {
    const group = groups.get(account.connectionId);

    if (group === undefined) {
      groups.set(account.connectionId, {
        connectionId: account.connectionId,
        institutionName: account.institutionName ?? "Other",
        accounts: [account],
      });
    } else {
      group.accounts.push(account);
    }
  }

  return [...groups.values()];
}

function ConnectionGroupFields({
  group,
  hidden,
  onToggleAccount,
  onToggleGroup,
}: {
  group: ConnectionGroup;
  hidden: Set<string>;
  onToggleAccount: (accountId: string, show: boolean) => void;
  onToggleGroup: (group: ConnectionGroup, show: boolean) => void;
}) {
  const hiddenInGroup = group.accounts.filter((account) => hidden.has(account.id)).length;
  const groupChecked = hiddenInGroup === 0;
  const groupIndeterminate = hiddenInGroup > 0 && hiddenInGroup < group.accounts.length;

  return (
    <div className="flex flex-col">
      <label className="flex min-h-9 items-center gap-3 type-subheadline font-semibold">
        <Checkbox
          checked={groupIndeterminate ? "indeterminate" : groupChecked}
          onCheckedChange={(checked) => {
            onToggleGroup(group, checked === true);
          }}
        />
        {group.institutionName}
      </label>
      <div className="flex flex-col pl-8">
        {group.accounts.map((account) => (
          <label key={account.id} className="flex min-h-9 items-center gap-3 type-subheadline">
            <Checkbox
              checked={!hidden.has(account.id)}
              onCheckedChange={(checked) => {
                onToggleAccount(account.id, checked === true);
              }}
            />
            {account.displayName}
            {account.mask === null ? null : ` ••${account.mask}`}
          </label>
        ))}
      </div>
    </div>
  );
}

function FilterButton({ hiddenCount, ...props }: { hiddenCount: number }) {
  return (
    <Button
      variant={hiddenCount === 0 ? "outline" : "default"}
      size="icon"
      aria-label={hiddenCount === 0 ? "Filter accounts" : `Filter accounts, ${hiddenCount} hidden`}
      {...props}
    >
      <ListFilterIcon />
    </Button>
  );
}

export function TransactionsFilter() {
  const [searchParams, setSearchParams] = useSearchParams();
  const accounts = useAllCashAccounts();

  const hidden = new Set(searchParams.getAll("hide"));

  function setHidden(next: Set<string>) {
    const params = new URLSearchParams(searchParams);

    params.delete("hide");

    for (const accountId of next) {
      params.append("hide", accountId);
    }

    setSearchParams(params);
  }

  function toggleAccount(accountId: string, show: boolean) {
    const next = new Set(hidden);

    if (show) {
      next.delete(accountId);
    } else {
      next.add(accountId);
    }

    setHidden(next);
  }

  function toggleGroup(group: ConnectionGroup, show: boolean) {
    const next = new Set(hidden);

    for (const account of group.accounts) {
      if (show) {
        next.delete(account.id);
      } else {
        next.add(account.id);
      }
    }

    setHidden(next);
  }

  if (accounts.data === undefined) {
    return (
      <Button variant="outline" size="icon" aria-label="Filter accounts" disabled>
        <ListFilterIcon />
      </Button>
    );
  }

  const groups = groupByConnection(accounts.data);
  const hiddenCount = accounts.data.filter((account) => hidden.has(account.id)).length;

  return (
    <Popover>
      <PopoverTrigger asChild>
        <FilterButton hiddenCount={hiddenCount} />
      </PopoverTrigger>
      <PopoverContent align="end" className="w-80">
        <div className="flex items-center justify-between">
          <p className="type-headline">Accounts</p>
          <Button
            variant="ghost"
            size="xs"
            onClick={() => {
              setHidden(
                hiddenCount === 0 ? new Set(accounts.data.map((account) => account.id)) : new Set(),
              );
            }}
          >
            {hiddenCount === 0 ? "Hide all" : "Show all"}
          </Button>
        </div>
        <div className="flex max-h-80 flex-col gap-3 overflow-y-auto">
          {groups.map((group) => (
            <ConnectionGroupFields
              key={group.connectionId}
              group={group}
              hidden={hidden}
              onToggleAccount={toggleAccount}
              onToggleGroup={toggleGroup}
            />
          ))}
        </div>
      </PopoverContent>
    </Popover>
  );
}
