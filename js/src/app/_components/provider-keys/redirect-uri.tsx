import { CopyIcon } from "lucide-react";

import { Button } from "@/components/ui/button";
import { copyToClipboard } from "@/lib/clipboard";

export function RedirectUri({ uri }: { uri: string }) {
  return (
    <div className="flex items-center gap-2 rounded-xl bg-input py-1 pr-1 pl-3 text-foreground">
      <code className="min-w-0 flex-1 type-footnote [overflow-wrap:anywhere] select-all">
        {uri}
      </code>
      <Button
        type="button"
        size="icon-sm"
        variant="ghost"
        aria-label="Copy redirect URI"
        onClick={() => {
          void copyToClipboard(uri, "Couldn’t copy. Select the URI instead.");
        }}
      >
        <CopyIcon />
      </Button>
    </div>
  );
}
