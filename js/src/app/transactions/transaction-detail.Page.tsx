import { useParams } from "react-router";

import { TransactionDetailPanel } from "@/components/transaction-detail-panel";
import { formatSpendingCategory } from "@/lib/format";

interface DetailParams {
  category?: string | undefined;
  budgetId?: string | undefined;
  subscriptionId?: string | undefined;
}

function backTarget({ category, budgetId, subscriptionId }: DetailParams) {
  if (subscriptionId !== undefined) {
    return { backLabel: "Subscription", backTo: `/subscriptions/${subscriptionId}` };
  }

  if (budgetId !== undefined) {
    return { backLabel: "Budget", backTo: `/budgets/${budgetId}` };
  }

  if (category !== undefined) {
    return { backLabel: formatSpendingCategory(category), backTo: `/spending/${category}` };
  }

  return { backLabel: "Transactions", backTo: "/transactions" };
}

export function TransactionDetailPage() {
  const { transactionId = "", ...params } = useParams();
  const { backLabel, backTo } = backTarget(params);

  return (
    <TransactionDetailPanel transactionId={transactionId} backLabel={backLabel} backTo={backTo} />
  );
}
