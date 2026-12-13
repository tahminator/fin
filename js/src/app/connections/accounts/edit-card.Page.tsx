import { useLocation, useNavigate, useParams } from "react-router";

import { accountEditPath } from "@/app/connections/_components/account-links";
import { CardArtPicker } from "@/app/connections/_components/card-art-picker";
import { DetailPanel } from "@/components/detail-panel";
import { ErrorState } from "@/components/error-state";
import { LoadingState } from "@/components/loading-state";
import { useAccount } from "@/lib/queries/accounts";

export function AccountEditCardPage() {
  const { accountId = "" } = useParams();
  const account = useAccount(accountId);
  const navigate = useNavigate();
  const location = useLocation();
  const backLabel = "Edit account";

  const done = () => {
    if (location.key === "default") {
      void navigate(accountEditPath(accountId), { replace: true, preventScrollReset: true });
    } else {
      void navigate(-1);
    }
  };

  if (account.isPending) {
    return (
      <DetailPanel title="Choose card" backLabel={backLabel} backTo={accountEditPath(accountId)}>
        <LoadingState />
      </DetailPanel>
    );
  }

  if (account.isError) {
    return (
      <DetailPanel title="Choose card" backLabel={backLabel} backTo={accountEditPath(accountId)}>
        <ErrorState error={account.error} onRetry={account.refetch} />
      </DetailPanel>
    );
  }

  return (
    <DetailPanel title="Choose card" backLabel={backLabel} backTo={accountEditPath(accountId)}>
      <CardArtPicker account={account.data} onDone={done} />
    </DetailPanel>
  );
}
