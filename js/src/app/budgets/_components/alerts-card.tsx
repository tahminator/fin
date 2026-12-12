import { AlertsSwitch } from "@/app/budgets/_components/alerts-switch";
import { AlertsDenied, AlertsUnsupported } from "@/app/budgets/_components/alerts-unavailable";
import { SendTestButton } from "@/app/budgets/_components/send-test-button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { usePushStatus } from "@/lib/hooks/use-push-status";
import type { PushStatus } from "@/lib/hooks/use-push-status";

function AlertsContent({ status }: { status: Exclude<PushStatus, "disabled"> }) {
  if (status === "unsupported") {
    return <AlertsUnsupported />;
  }

  if (status === "denied") {
    return <AlertsDenied />;
  }

  return (
    <>
      <AlertsSwitch on={status === "on"} />
      {status === "on" ? <SendTestButton /> : null}
    </>
  );
}

export function AlertsCard() {
  const status = usePushStatus();

  if (status === null || status === "disabled") {
    return null;
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>Alerts</CardTitle>
        <CardDescription>Get a notification when spending goes over a budget.</CardDescription>
      </CardHeader>
      <CardContent className="flex flex-col gap-4">
        <AlertsContent status={status} />
      </CardContent>
    </Card>
  );
}
