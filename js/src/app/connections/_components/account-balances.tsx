import { ListRow, ListRowLabel, ListSection } from "@/components/list-section";
import { formatMoney } from "@/lib/format";
import type { Account } from "@/lib/types/api";

interface BalanceRow {
  label: string;
  amount: string;
}

function balanceLabels(account: Account): [string, string | null][] {
  if (account.type === "credit") {
    return [
      ["Balance", account.currentBalance],
      ["Available credit", account.availableBalance],
    ];
  }

  if (account.type === "depository") {
    return [
      ["Current", account.currentBalance],
      ["Available", account.availableBalance],
    ];
  }

  return [["Balance", account.currentBalance]];
}

function balanceRows(account: Account): BalanceRow[] {
  return balanceLabels(account).flatMap(([label, amount]) =>
    amount === null ? [] : [{ label, amount }],
  );
}

export function AccountBalances({ account }: { account: Account }) {
  const rows = balanceRows(account);

  if (rows.length === 0) {
    return null;
  }

  return (
    <ListSection header="Balance">
      {rows.map((row) => (
        <ListRow key={row.label}>
          <ListRowLabel title={row.label} />
          <p className="shrink-0 type-headline tabular-nums">
            {formatMoney(row.amount, account.currency)}
          </p>
        </ListRow>
      ))}
    </ListSection>
  );
}
