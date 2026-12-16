import { ListRow, ListRowLabel, ListSection } from "@/components/list-section";
import { TransactionCategorySelect } from "@/components/transaction-category-select";
import { TransactionCustomCategoryRow } from "@/components/transaction-custom-category-row";
import { TransactionNoteRow } from "@/components/transaction-note-row";
import { TransactionPaidBackSwitch } from "@/components/transaction-paid-back-switch";
import { TransactionSubscriptionSwitch } from "@/components/transaction-subscription-switch";
import { formatDate, formatMoney, isNegative } from "@/lib/format";
import type { TransactionDetail } from "@/lib/types/api";
import { cn } from "@/lib/utils";

function valueOrDash(value: string | null | undefined): string {
  return value === null || value === undefined || value === "" ? "—" : value;
}

function AmountSection({ data }: { data: TransactionDetail }) {
  return (
    <ListSection
      header="Amount"
      footer="Turn on Paid back when someone paid you back for this. It stays in your transactions but doesn't count toward spending or budgets."
    >
      <ListRow>
        <ListRowLabel title="Amount" />
        <p
          className={cn(
            "shrink-0 type-body tabular-nums",
            data.excluded ? "text-muted-foreground line-through" : null,
          )}
        >
          {formatMoney(data.amount, data.currency)}
        </p>
      </ListRow>
      <TransactionPaidBackSwitch transaction={data} />
      <TransactionNoteRow transaction={data} />
    </ListSection>
  );
}

export function TransactionDetailView({ data }: { data: TransactionDetail }) {
  return (
    <>
      <AmountSection data={data} />
      <ListSection
        header="Details"
        footer="Transfers, income and loan payments don't count toward budgets or spending."
      >
        <ListRow>
          <ListRowLabel title="Name" />
          <p className="max-w-[60%] text-right type-body text-muted-foreground">{data.name}</p>
        </ListRow>
        <ListRow>
          <ListRowLabel title="Merchant" />
          <p className="max-w-[60%] text-right type-body text-muted-foreground">
            {valueOrDash(data.merchantName)}
          </p>
        </ListRow>
        <ListRow>
          <ListRowLabel title="Account" />
          <p className="max-w-[60%] text-right type-body text-muted-foreground">
            {data.accountName}
          </p>
        </ListRow>
        <ListRow>
          <ListRowLabel title="Posted" />
          <p className="type-body text-muted-foreground">{formatDate(data.postedOn)}</p>
        </ListRow>
        <ListRow>
          <ListRowLabel title="Authorized" />
          <p className="type-body text-muted-foreground">
            {data.authorizedOn === null ? "—" : formatDate(data.authorizedOn)}
          </p>
        </ListRow>
        <ListRow>
          <ListRowLabel
            title="Category"
            subtitle={data.categoryEdited ? "Changed by you" : undefined}
          />
          <TransactionCategorySelect transaction={data} />
        </ListRow>
        <TransactionCustomCategoryRow transaction={data} />
        {isNegative(data.amount) ? <TransactionSubscriptionSwitch transaction={data} /> : null}
        <ListRow>
          <ListRowLabel title="Status" />
          <p className="type-body text-muted-foreground">{data.pending ? "Pending" : "Posted"}</p>
        </ListRow>
      </ListSection>
      <ListSection header="Identifiers">
        <ListRow>
          <ListRowLabel title="Transaction ID" />
          <p className="max-w-[60%] truncate type-caption2 text-muted-foreground">{data.id}</p>
        </ListRow>
        <ListRow>
          <ListRowLabel title="External ID" />
          <p className="max-w-[60%] truncate type-caption2 text-muted-foreground">
            {data.externalId}
          </p>
        </ListRow>
        <ListRow>
          <ListRowLabel title="Account ID" />
          <p className="max-w-[60%] truncate type-caption2 text-muted-foreground">
            {data.accountId}
          </p>
        </ListRow>
      </ListSection>
    </>
  );
}
