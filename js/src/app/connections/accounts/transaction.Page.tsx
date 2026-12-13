import { useParams } from "react-router";

import { accountPath } from "@/app/connections/_components/account-links";
import { TransactionDetailPanel } from "@/components/transaction-detail-panel";
import { useAccount } from "@/lib/queries/accounts";

export function AccountTransactionPage() {
  const { accountId = "", transactionId = "" } = useParams();
  const account = useAccount(accountId);

  return (
    <TransactionDetailPanel
      transactionId={transactionId}
      backLabel={account.data?.displayName ?? "Account"}
      backTo={accountPath(accountId)}
    />
  );
}
