import { useIsStandalone } from "@/lib/hooks/use-is-standalone";
import { detectPlatform } from "@/lib/pwa/platform";

export function AlertsUnsupported() {
  const standalone = useIsStandalone();
  const platform = detectPlatform(navigator.userAgent, navigator.maxTouchPoints);
  const ios = platform === "ios-safari" || platform === "ios-other";

  return (
    <p className="type-subheadline text-muted-foreground">
      {ios && !standalone
        ? "Alerts need the installed app. Open fin from your Home Screen to turn them on."
        : "This browser can’t receive alerts. You’ll still see a banner in fin when you go over a budget."}
    </p>
  );
}

export function AlertsDenied() {
  return (
    <p className="type-subheadline text-muted-foreground">
      Notifications for fin are blocked. To get alerts, allow notifications for fin in your device’s
      Settings, or in your browser’s site settings, then come back here.
    </p>
  );
}
