import { SettingsIcon } from "lucide-react";
import { Link, useLocation } from "react-router";

import { RefreshButton } from "@/app/_components/refresh-button";
import { Button } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import { tabTitle } from "@/lib/back-label";
import { useIsScrolled } from "@/lib/hooks/use-is-scrolled";
import { cn } from "@/lib/utils";

export function Toolbar() {
  const scrolled = useIsScrolled();
  const location = useLocation();

  return (
    <header
      className={cn(
        "sticky top-0 z-20 border-b border-transparent pt-[env(safe-area-inset-top)] transition-[background-color,border-color] duration-250",
        scrolled ? "toolbar-uniform" : null,
      )}
    >
      <div className="mx-auto flex h-13.5 max-w-2xl items-center justify-end px-4">
        <div className="flex items-center rounded-full glass-sm">
          <RefreshButton />
          <Separator orientation="vertical" className="my-2.5 bg-foreground/15" />
          <Button variant="ghost" size="icon-lg" className="text-foreground" asChild>
            <Link
              to="/settings"
              state={{ backLabel: tabTitle(location.pathname) }}
              aria-label="Settings"
            >
              <SettingsIcon />
            </Link>
          </Button>
        </div>
      </div>
    </header>
  );
}
