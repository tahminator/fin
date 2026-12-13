import { accountKind } from "@/app/connections/_components/account-labels";
import { ListRow, ListRowLabel, ListSection } from "@/components/list-section";
import { formatAge } from "@/lib/format";
import { useNow } from "@/lib/hooks/use-now";
import type { Account, Connection } from "@/lib/types/api";

interface DetailRow {
  label: string;
  value: string;
}

function syncedLabel(connection: Connection, now: number): string {
  return connection.lastSyncedAt === null
    ? "Never"
    : `${formatAge(connection.lastSyncedAt, now)} ago`;
}

function detailRows(
  account: Account,
  connection: Connection | undefined,
  now: number,
): DetailRow[] {
  const rows: DetailRow[] = [];

  if (account.nickname !== null) {
    rows.push({ label: "Bank name", value: account.name });
  }

  if (account.officialName !== null && account.officialName !== account.name) {
    rows.push({ label: "Official name", value: account.officialName });
  }

  rows.push({ label: "Type", value: accountKind(account) });

  if (account.mask !== null) {
    rows.push({ label: "Account number", value: `••${account.mask}` });
  }

  if (account.institutionName !== null) {
    rows.push({ label: "Institution", value: account.institutionName });
  }

  if (account.currency !== null) {
    rows.push({ label: "Currency", value: account.currency });
  }

  if (connection !== undefined) {
    rows.push({ label: "Last synced", value: syncedLabel(connection, now) });
  }

  return rows;
}

interface AccountDetailsProps {
  account: Account;
  connection: Connection | undefined;
}

export function AccountDetails({ account, connection }: AccountDetailsProps) {
  const now = useNow();

  return (
    <ListSection header="Details">
      {detailRows(account, connection, now).map((row) => (
        <ListRow key={row.label}>
          <ListRowLabel title={row.label} />
          <p className="max-w-[60%] truncate text-right type-body text-muted-foreground">
            {row.value}
          </p>
        </ListRow>
      ))}
    </ListSection>
  );
}
