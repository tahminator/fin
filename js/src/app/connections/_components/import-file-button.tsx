import { UploadIcon } from "lucide-react";
import type { ChangeEvent } from "react";
import { toast } from "sonner";

import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import { errorMessage } from "@/lib/errors";
import { formatDate } from "@/lib/format";
import { useImportAccountTransactions } from "@/lib/queries/accounts";
import type { ImportResult } from "@/lib/types/api";

const maxFileBytes = 5_000_000;

function resultMessage(result: ImportResult): string {
  const added = `Imported ${result.imported.toLocaleString()} of ${result.rows.toLocaleString()} transactions.`;

  if (result.overlapping === 0) {
    return added;
  }

  return `${added} Skipped ${result.overlapping.toLocaleString()} from ${formatDate(result.providerStartsOn)} on, which the bank sync already has.`;
}

interface ImportFileButtonProps {
  accountId: string;
  institution: string;
  disabled: boolean;
}

export function ImportFileButton({ accountId, institution, disabled }: ImportFileButtonProps) {
  const importFile = useImportAccountTransactions();

  async function upload(event: ChangeEvent<HTMLInputElement>) {
    const input = event.currentTarget;
    const file = input.files?.[0];
    input.value = "";

    if (file === undefined) {
      return;
    }

    if (file.size > maxFileBytes) {
      toast.error("That file is larger than 5 MB.");

      return;
    }

    const csv = await file.text();

    importFile.mutate(
      { params: { path: { accountId } }, body: { csv } },
      {
        onSuccess: (result) => {
          toast.success(resultMessage(result));
        },
        onError: (error) => {
          toast.error(errorMessage(error));
        },
      },
    );
  }

  const busy = importFile.isPending;

  return (
    <Button
      variant="ghost"
      className="-mx-4 h-auto min-h-13 w-[calc(100%+2rem)] justify-start gap-3 rounded-none px-4 text-primary has-[input:disabled]:opacity-50"
      asChild
    >
      <label>
        {busy ? <Spinner /> : <UploadIcon aria-hidden="true" />}
        <span className="type-body">{busy ? "Importing…" : `Import ${institution} CSV`}</span>
        <input
          type="file"
          accept=".csv,text/csv"
          className="sr-only"
          disabled={disabled || busy}
          onChange={(event) => {
            void upload(event);
          }}
        />
      </label>
    </Button>
  );
}
