import { RefreshCwIcon } from "lucide-react";
import { toast } from "sonner";

import { Button } from "@/components/ui/button";
import { errorMessage } from "@/lib/errors";
import { useSyncAll } from "@/lib/queries/connections";
import type { SyncSummary } from "@/lib/types/api";

function showSyncProblems(summary: SyncSummary) {
  if (summary.failed > 0) {
    toast.error(`${summary.failed} connection${summary.failed === 1 ? "" : "s"} failed to refresh`);
  }
}

export function RefreshButton() {
  const syncAll = useSyncAll();

  return (
    <Button
      variant="ghost"
      size="icon-lg"
      className="text-foreground"
      aria-label="Refresh all connections"
      disabled={syncAll.isPending}
      onClick={() => {
        syncAll.mutate(
          {},
          {
            onSuccess: showSyncProblems,
            onError: (error) => {
              toast.error("Refresh failed", { description: errorMessage(error) });
            },
          },
        );
      }}
    >
      <RefreshCwIcon className={syncAll.isPending ? "animate-spin" : undefined} />
    </Button>
  );
}
