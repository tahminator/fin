import { useParams } from "react-router";

import { TransactionDetailPanel } from "@/components/transaction-detail-panel";
import { formatSpendingCategory } from "@/lib/format";

export function TransactionDetailPage() {
  const { transactionId = "", category } = useParams();
  const backLabel = category === undefined ? "Transactions" : formatSpendingCategory(category);
  const backTo = category === undefined ? "/transactions" : `/categories/${category}`;

  return (
    <TransactionDetailPanel transactionId={transactionId} backLabel={backLabel} backTo={backTo} />
  );
}
