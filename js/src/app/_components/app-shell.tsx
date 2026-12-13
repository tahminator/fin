import { UNSAFE_LocationContext } from "react-router";

import { ReauthBanner } from "@/app/_components/reauth-banner";
import { TabBar } from "@/app/_components/tab-bar";
import { Toolbar } from "@/app/_components/toolbar";
import { useBackgroundOutlet } from "@/lib/hooks/use-background-outlet";
import { usePushResync } from "@/lib/hooks/use-push-resync";

const LocationProvider = UNSAFE_LocationContext.Provider;

function isOverlay(pathname: string): boolean {
  return pathname === "/settings" || pathname.startsWith("/settings/");
}

export function AppShell() {
  usePushResync();

  const { background, overlay } = useBackgroundOutlet(isOverlay);

  return (
    <div className="flex min-h-dvh flex-col">
      <Toolbar />
      <main className="mx-auto flex w-full max-w-2xl flex-1 flex-col gap-6 px-4 pt-1 pb-[calc(env(safe-area-inset-bottom)+6.5rem)]">
        <ReauthBanner />
        {background === null ? null : (
          <LocationProvider value={background.context}>{background.outlet}</LocationProvider>
        )}
      </main>
      <TabBar />
      {overlay}
    </div>
  );
}
