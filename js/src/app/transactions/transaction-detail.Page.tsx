import { useParams } from "react-router";

import { TransactionDetailView } from "@/app/transactions/_components/transaction-detail";
import { DetailPanel } from "@/components/detail-panel";
import { ErrorState } from "@/components/error-state";
import { LoadingState } from "@/components/loading-state";
import { formatSpendingCategory } from "@/lib/format";
import { useDetailTitle } from "@/lib/hooks/use-detail-title";
import { useTransaction } from "@/lib/queries/transactions";

export function TransactionDetailPage() {
  const params = useParams();
  const { transactionId = "", category } = params;
  const backLabel = category === undefined ? "Transactions" : formatSpendingCategory(category);
  const backTo = category === undefined ? "/transactions" : `/categories/${category}`;
  const title = useDetailTitle("Transaction");
  const transaction = useTransaction(transactionId);

  if (transaction.isPending) {
    return (
      <DetailPanel title={title} backLabel={backLabel} backTo={backTo}>
        <LoadingState />
      </DetailPanel>
    );
  }

  if (transaction.isError) {
    return (
      <DetailPanel title={title} backLabel={backLabel} backTo={backTo}>
        <ErrorState error={transaction.error} onRetry={transaction.refetch} />
      </DetailPanel>
    );
  }

  const { data } = transaction;

  return (
    <DetailPanel title={title} backLabel={backLabel} backTo={backTo}>
      <TransactionDetailView data={data} />
    </DetailPanel>
  );
}
