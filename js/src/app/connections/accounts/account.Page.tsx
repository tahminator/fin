import { Link, Outlet, useParams } from "react-router";

import { accountEditPath } from "@/app/connections/_components/account-links";
import { AccountView } from "@/app/connections/_components/account-view";
import { DetailPanel } from "@/components/detail-panel";
import { Button } from "@/components/ui/button";

export function AccountPage() {
  const { accountId = "" } = useParams();

  return (
    <>
      <DetailPanel
        backLabel="Connections"
        backTo="/connections"
        trailing={
          <Button variant="ghost" className="h-11 rounded-full glass-sm px-4 text-primary" asChild>
            <Link to={accountEditPath(accountId)}>Edit</Link>
          </Button>
        }
      >
        <AccountView accountId={accountId} />
      </DetailPanel>
      <Outlet />
    </>
  );
}
