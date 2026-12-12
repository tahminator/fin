import { CheckIcon } from "lucide-react";
import type { ReactNode } from "react";

import { Badge } from "@/components/ui/badge";

interface KeyStatusBadgeProps {
  configured: boolean;
  children: ReactNode;
}

export function KeyStatusBadge({ configured, children }: KeyStatusBadgeProps) {
  if (!configured) {
    return <Badge variant="outline">Not set up</Badge>;
  }

  return (
    <Badge variant="secondary">
      <CheckIcon />
      {children}
    </Badge>
  );
}
