import { useId } from "react";
import { toast } from "sonner";

import { ListRow } from "@/components/list-section";
import { errorMessage } from "@/lib/errors";
import { useSetTransactionNote } from "@/lib/queries/transactions";
import type { TransactionDetail } from "@/lib/types/api";

export function TransactionNoteRow({ transaction }: { transaction: TransactionDetail }) {
  const id = useId();
  const setNote = useSetTransactionNote();
  const saved = transaction.note ?? "";

  function save(value: string) {
    if (value.trim() === saved) {
      return;
    }

    setNote.mutate(
      { params: { path: { transactionId: transaction.id } }, body: { note: value } },
      {
        onSuccess: () => {
          toast.success(value.trim() === "" ? "Note removed" : "Note saved");
        },
        onError: (error) => {
          toast.error("Couldn’t save the note", { description: errorMessage(error) });
        },
      },
    );
  }

  return (
    <ListRow>
      <label htmlFor={id} className="shrink-0 type-body">
        Note
      </label>
      <input
        key={`${transaction.id}-${saved}`}
        id={id}
        defaultValue={saved}
        maxLength={500}
        placeholder="Add a note"
        enterKeyHint="done"
        className="min-w-0 flex-1 bg-transparent text-right type-body text-muted-foreground outline-none placeholder:text-muted-foreground/60 focus:text-foreground"
        onBlur={(event) => {
          save(event.currentTarget.value);
        }}
        onKeyDown={(event) => {
          if (event.key === "Enter") {
            event.currentTarget.blur();
          }
        }}
      />
    </ListRow>
  );
}
