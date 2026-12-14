import { ShieldIcon } from "lucide-react";

import { DeleteAccountCard } from "@/app/_components/delete-account/delete-account-card";
import { SettingsLinkRow } from "@/app/settings/_components/settings-link-row";
import { SignOutRow } from "@/app/settings/_components/sign-out-row";
import { ListSection } from "@/components/list-section";
import { useMe } from "@/lib/queries/me";

export function AccountSections() {
  const me = useMe();

  return (
    <>
      {me.data?.isAdmin === true ? (
        <ListSection>
          <SettingsLinkRow to="/settings/admin" icon={<ShieldIcon />} title="Admin" />
        </ListSection>
      ) : null}
      <ListSection>
        <SignOutRow />
      </ListSection>
      <DeleteAccountCard />
    </>
  );
}
