import { CheckIcon, CopyIcon } from "lucide-react";

import { Button } from "@/components/ui/button";
import { useCopy } from "@/lib/hooks/use-copy";

export function RedirectUri({ uri }: { uri: string }) {
  const clipboard = useCopy(uri, "Couldn’t copy. Select the URI instead.");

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
          void clipboard.copy();
        }}
      >
        {clipboard.copied ? <CheckIcon /> : <CopyIcon />}
      </Button>
    </div>
  );
}
