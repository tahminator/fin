import { Outlet, useParams } from "react-router";

import { AccountView } from "@/app/connections/_components/account-view";
import { DetailPanel } from "@/components/detail-panel";

export function AccountPage() {
  const { accountId = "" } = useParams();

  return (
    <>
      <DetailPanel backLabel="Connections" backTo="/connections">
        <AccountView accountId={accountId} />
      </DetailPanel>
      <Outlet />
    </>
  );
}
