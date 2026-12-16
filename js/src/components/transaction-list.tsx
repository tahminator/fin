import { ChevronUpIcon } from "lucide-react";
import { useState } from "react";
import { Link } from "react-router";

import { AccountLogo } from "@/components/account-logo";
import { InstitutionLogo } from "@/components/institution-logo";
import { ListRow, ListRowLabel, ListSection } from "@/components/list-section";
import { LoadMoreButton } from "@/components/load-more-button";
import { formatDate, formatMoney, isNegative } from "@/lib/format";
import type { Account, Transaction } from "@/lib/types/api";
import { cn } from "@/lib/utils";

interface DayGroup {
  date: string;
  transactions: Transaction[];
}

function groupByDay(transactions: Transaction[]): DayGroup[] {
  const groups: DayGroup[] = [];

  for (const transaction of transactions) {
    const current = groups.at(-1);

    if (current?.date === transaction.postedOn) {
      current.transactions.push(transaction);
    } else {
      groups.push({ date: transaction.postedOn, transactions: [transaction] });
    }
  }

  return groups;
}

interface TransactionRowProps {
  transaction: Transaction;
  accountsById: ReadonlyMap<string, Account>;
  basePath: string;
}

function transactionSubtitle(transaction: Transaction): string {
  const parts = [
    transaction.excluded ? "Paid back" : null,
    transaction.pending ? "Pending" : null,
    transaction.note ?? transaction.accountName,
  ];

  return parts.filter((part) => part !== null).join(" · ");
}

function TransactionRow({ transaction, accountsById, basePath }: TransactionRowProps) {
  const account = accountsById.get(transaction.accountId);

  return (
    <ListRow className="p-0 not-first:before:left-17">
      <Link
        to={`${basePath}/${transaction.id}`}
        state={{ title: transaction.merchantName ?? transaction.name }}
        preventScrollReset
        className="flex min-h-13 w-full items-center gap-3 px-4 py-2 active:bg-fill"
      >
        <span className="flex w-10 shrink-0 items-center justify-center">
          {account === undefined ? (
            <InstitutionLogo url={null} />
          ) : (
            <AccountLogo account={account} />
          )}
        </span>
        <ListRowLabel
          title={transaction.merchantName ?? transaction.name}
          subtitle={transactionSubtitle(transaction)}
        />
        <p
          className={cn(
            "shrink-0 type-body tabular-nums",
            isNegative(transaction.amount) ? null : "text-success",
            transaction.excluded ? "text-muted-foreground line-through" : null,
          )}
        >
          {formatMoney(transaction.amount, transaction.currency)}
        </p>
      </Link>
    </ListRow>
  );
}

function dayTotal(transactions: Transaction[]): string | null {
  const currencies = new Set(transactions.map((transaction) => transaction.currency));
  const [currency] = currencies;

  if (currencies.size !== 1 || currency === undefined) {
    return null;
  }

  const total = transactions.reduce((sum, transaction) => sum + Number(transaction.amount), 0);

  return formatMoney(total.toFixed(2), currency);
}

function daySummary(transactions: Transaction[]): string {
  const count = transactions.length === 1 ? "1 transaction" : `${transactions.length} transactions`;
  const total = dayTotal(transactions);

  return total === null ? count : `${count} · ${total}`;
}

interface DaySectionProps {
  group: DayGroup;
  accountsById: ReadonlyMap<string, Account>;
  basePath: string;
}

function DaySection({ group, accountsById, basePath }: DaySectionProps) {
  const [collapsed, setCollapsed] = useState(false);
  const listId = `day-${group.date}`;

  return (
    <section className="flex flex-col gap-1.5">
      <h2>
        <button
          type="button"
          aria-expanded={!collapsed}
          aria-controls={listId}
          onClick={() => {
            setCollapsed(!collapsed);
          }}
          className="flex w-full items-center gap-2 rounded-lg px-4 text-left type-footnote text-muted-foreground uppercase active:opacity-60"
        >
          <span className="min-w-0 flex-1 truncate">
            {formatDate(group.date)}
            {collapsed ? (
              <span className="normal-case tabular-nums"> · {daySummary(group.transactions)}</span>
            ) : null}
          </span>
          <ChevronUpIcon
            aria-hidden
            className={cn(
              "size-4 shrink-0 transition-transform motion-reduce:transition-none",
              collapsed ? "rotate-180" : null,
            )}
          />
          <span className="sr-only">{collapsed ? "Show" : "Hide"} transactions</span>
        </button>
      </h2>
      {collapsed ? null : (
        <ul id={listId} className="overflow-hidden rounded-[26px] bg-card">
          {group.transactions.map((transaction) => (
            <TransactionRow
              key={transaction.id}
              transaction={transaction}
              accountsById={accountsById}
              basePath={basePath}
            />
          ))}
        </ul>
      )}
    </section>
  );
}

interface TransactionListProps {
  transactions: Transaction[];
  accountsById: ReadonlyMap<string, Account>;
  basePath: string;
  hasMore: boolean;
  loadingMore: boolean;
  onLoadMore: () => Promise<unknown>;
}

export function TransactionList({
  transactions,
  accountsById,
  basePath,
  hasMore,
  loadingMore,
  onLoadMore,
}: TransactionListProps) {
  return (
    <div className="flex flex-col gap-6">
      {groupByDay(transactions).map((group) => (
        <DaySection
          key={group.date}
          group={group}
          accountsById={accountsById}
          basePath={basePath}
        />
      ))}
      {hasMore ? (
        <ListSection>
          <ListRow className="p-0">
            <LoadMoreButton loading={loadingMore} onLoadMore={onLoadMore} />
          </ListRow>
        </ListSection>
      ) : null}
    </div>
  );
}
