import type { Account } from "@/lib/types/api";

export function accountKind(account: Pick<Account, "subtype" | "type">): string {
  const kind = account.subtype ?? account.type;

  return kind.charAt(0).toUpperCase() + kind.slice(1);
}

export function accountSubtitle(account: Account): string {
  const kind =
    account.mask === null ? accountKind(account) : `${accountKind(account)} ••${account.mask}`;

  return account.institutionName === null ? kind : `${account.institutionName} · ${kind}`;
}
