import type { To } from "react-router";

import { DetailPanel } from "@/components/detail-panel";
import { ErrorState } from "@/components/error-state";
import { DetailListSkeleton } from "@/components/skeletons";
import { TransactionDetailView } from "@/components/transaction-detail";
import { useDetailTitle } from "@/lib/hooks/use-detail-title";
import { useTransaction } from "@/lib/queries/transactions";

interface TransactionDetailPanelProps {
  transactionId: string;
  backLabel: string;
  backTo: To;
}

function TransactionDetailContent({ transactionId }: { transactionId: string }) {
  const transaction = useTransaction(transactionId);

  if (transaction.isPending) {
    return <DetailListSkeleton />;
  }

  if (transaction.isError) {
    return <ErrorState error={transaction.error} onRetry={transaction.refetch} />;
  }

  return <TransactionDetailView data={transaction.data} />;
}

export function TransactionDetailPanel({
  transactionId,
  backLabel,
  backTo,
}: TransactionDetailPanelProps) {
  const title = useDetailTitle("Transaction");

  return (
    <DetailPanel title={title} backLabel={backLabel} backTo={backTo}>
      <TransactionDetailContent transactionId={transactionId} />
    </DetailPanel>
  );
}
