import { CopyIcon } from "lucide-react";

import { ListRow, ListSection } from "@/components/list-section";
import { Button } from "@/components/ui/button";
import { copyToClipboard } from "@/lib/clipboard";

export function McpEndpoint() {
  const endpoint = `${globalThis.location.origin}/mcp`;

  return (
    <ListSection
      header="MCP server"
      footer={
        <>
          In Claude, add a custom connector with this URL. In Claude Code, run{" "}
          <code className="[overflow-wrap:anywhere]">
            claude mcp add --transport http fin {endpoint}
          </code>
          .
        </>
      }
    >
      <ListRow>
        <code className="min-w-0 flex-1 truncate type-body select-all">{endpoint}</code>
        <Button
          size="icon-sm"
          variant="ghost"
          aria-label="Copy MCP server URL"
          onClick={() => {
            void copyToClipboard(endpoint, "Couldn’t copy. Select the URL instead.");
          }}
        >
          <CopyIcon />
        </Button>
      </ListRow>
    </ListSection>
  );
}
