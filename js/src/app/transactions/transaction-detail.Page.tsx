import { useParams } from "react-router";

import { TransactionDetailPanel } from "@/components/transaction-detail-panel";
import { formatSpendingCategory } from "@/lib/format";

function backTarget(category: string | undefined, budgetId: string | undefined) {
  if (budgetId !== undefined) {
    return { backLabel: "Budget", backTo: `/budgets/${budgetId}` };
  }

  if (category !== undefined) {
    return { backLabel: formatSpendingCategory(category), backTo: `/spending/${category}` };
  }

  return { backLabel: "Transactions", backTo: "/transactions" };
}

export function TransactionDetailPage() {
  const { transactionId = "", category, budgetId } = useParams();
  const { backLabel, backTo } = backTarget(category, budgetId);

  return (
    <TransactionDetailPanel transactionId={transactionId} backLabel={backLabel} backTo={backTo} />
  );
}
