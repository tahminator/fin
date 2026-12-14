import { BotIcon, KeyRoundIcon } from "lucide-react";
import { Outlet } from "react-router";

import { ThemePicker } from "@/app/_components/theme-provider";
import { AccountSections } from "@/app/settings/_components/account-sections";
import { SettingsFooter } from "@/app/settings/_components/settings-footer";
import { SettingsLinkRow } from "@/app/settings/_components/settings-link-row";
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
        <SettingsLinkRow to="/settings/keys" icon={<KeyRoundIcon />} title="Provider keys" />
        <SettingsLinkRow to="/settings/apps" icon={<BotIcon />} title="MCP" />
      </ListSection>
      <AccountSections />
      <SettingsFooter />
      <Outlet />
    </DetailPanel>
  );
}
