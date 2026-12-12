import { Outlet } from "react-router";

import { NotificationBanner } from "@/app/_components/notification-banner";
import { TabBar } from "@/app/_components/tab-bar";
import { Toolbar } from "@/app/_components/toolbar";
import { usePushResync } from "@/lib/hooks/use-push-resync";

export function AppShell() {
  usePushResync();

  return (
    <div className="flex min-h-dvh flex-col">
      <Toolbar />
      <main className="mx-auto flex w-full max-w-2xl flex-1 flex-col gap-6 px-4 pt-1 pb-[calc(env(safe-area-inset-bottom)+6.5rem)]">
        <NotificationBanner />
        <Outlet />
      </main>
      <TabBar />
    </div>
  );
}
