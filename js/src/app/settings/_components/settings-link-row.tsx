import { ChevronRightIcon } from "lucide-react";
import type { ReactNode } from "react";
import { Link } from "react-router";

import { ListRow, ListRowLabel } from "@/components/list-section";

interface SettingsLinkRowProps {
  to: string;
  icon: ReactNode;
  title: string;
}

export function SettingsLinkRow({ to, icon, title }: SettingsLinkRowProps) {
  return (
    <ListRow className="p-0 not-first:before:left-17">
      <Link
        to={to}
        preventScrollReset
        className="flex min-h-13 w-full items-center gap-3 px-4 py-2 active:bg-fill"
      >
        <span className="flex size-10 shrink-0 items-center justify-center rounded-xl bg-primary/15 text-primary [&_svg]:size-5">
          {icon}
        </span>
        <ListRowLabel title={title} />
        <ChevronRightIcon className="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
      </Link>
    </ListRow>
  );
}
