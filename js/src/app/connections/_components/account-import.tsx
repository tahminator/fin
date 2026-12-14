import { ClearImportButton } from "@/app/connections/_components/clear-import-button";
import { ImportFileButton } from "@/app/connections/_components/import-file-button";
import { ListRow, ListRowLabel, ListSection } from "@/components/list-section";
import { formatDate } from "@/lib/format";
import { useAccountImport } from "@/lib/queries/accounts";
import type { AccountImport } from "@/lib/types/api";

interface ImportedLabel {
  title: string;
  subtitle: string;
}

function importedLabel(status: AccountImport): ImportedLabel {
  if (status.importedCount === 0 || status.importedFrom === null || status.importedTo === null) {
    return { title: "Imported", subtitle: "None yet" };
  }

  const noun = status.importedCount === 1 ? "transaction" : "transactions";

  return {
    title: `${status.importedCount.toLocaleString()} imported ${noun}`,
    subtitle: `${formatDate(status.importedFrom)} – ${formatDate(status.importedTo)}`,
  };
}

function importFooter(status: AccountImport, institution: string): string {
  if (status.providerStartsOn === null) {
    return `Sync this account first. Then upload a CSV export from ${institution} online banking to add older transactions.`;
  }

  return `Upload a CSV export from ${institution} online banking. Only transactions before ${formatDate(status.providerStartsOn)} are added, so nothing the bank sync already has is replaced.`;
}

export function AccountImportSection({ accountId }: { accountId: string }) {
  const status = useAccountImport(accountId);

  if (!status.isSuccess || !status.data.supported || status.data.institution === null) {
    return null;
  }

  const { data } = status;
  const institution = data.institution ?? "";
  const imported = importedLabel(data);

  return (
    <ListSection header="Older history" footer={importFooter(data, institution)}>
      <ListRow>
        <ListRowLabel title="Bank sync starts" />
        <p className="shrink-0 type-body text-muted-foreground">
          {data.providerStartsOn === null ? "Not synced yet" : formatDate(data.providerStartsOn)}
        </p>
      </ListRow>
      <ListRow>
        <ListRowLabel title={imported.title} subtitle={imported.subtitle} />
        {data.importedCount > 0 ? <ClearImportButton accountId={accountId} /> : null}
      </ListRow>
      <ListRow>
        <ImportFileButton
          accountId={accountId}
          institution={institution}
          disabled={data.providerStartsOn === null}
        />
      </ListRow>
    </ListSection>
  );
}
