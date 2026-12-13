import { BotIcon, KeyRoundIcon } from "lucide-react";
import { Link, Outlet } from "react-router";

import { DeleteAccountCard } from "@/app/_components/delete-account/delete-account-card";
import { ThemePicker } from "@/app/_components/theme-provider";
import { SettingsLinkRow } from "@/app/settings/_components/settings-link-row";
import { SignOutRow } from "@/app/settings/_components/sign-out-row";
import { DetailPanel } from "@/components/detail-panel";
import { ListRow, ListSection } from "@/components/list-section";
import { useBackLabel } from "@/lib/hooks/use-back-label";

export function SettingsPage() {
  const backLabel = useBackLabel("Home");

  return (
    <DetailPanel title="Settings" backLabel={backLabel} backTo="/">
      <ListSection header="Appearance">
        <ListRow className="py-2">
          <ThemePicker />
        </ListRow>
      </ListSection>
      <ListSection header="Integrations">
        <SettingsLinkRow to="/settings/keys" icon={<KeyRoundIcon />} title="Provider Keys" />
        <SettingsLinkRow to="/settings/apps" icon={<BotIcon />} title="MCP" />
      </ListSection>
      <ListSection>
        <SignOutRow />
      </ListSection>
      <DeleteAccountCard />
      <p className="px-1 text-center type-footnote text-muted-foreground">
        <Link to="/terms" className="font-medium text-primary">
          Terms you accepted
        </Link>
      </p>
      <Outlet />
    </DetailPanel>
  );
}
