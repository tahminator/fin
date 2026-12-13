import { ReconnectButton } from "@/app/connections/_components/connection-actions";
import { ListRow, ListRowLabel, ListSection } from "@/components/list-section";

export function AccountReauthNotice({ connectionId }: { connectionId: string }) {
  return (
    <ListSection>
      <ListRow>
        <ListRowLabel
          title="Sign-in needed"
          subtitle="Balances and transactions pause until you reconnect."
        />
        <ReconnectButton connectionId={connectionId} />
      </ListRow>
    </ListSection>
  );
}
