import { toast } from "sonner";

import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import { errorMessage, retryAfterSeconds } from "@/lib/errors";
import { useTestPushCooldown } from "@/lib/hooks/use-test-push-cooldown";
import { useTestPush } from "@/lib/queries/push";

const testCooldownSeconds = 60;

export function SendTestButton() {
  const test = useTestPush();
  const cooldown = useTestPushCooldown();
  const waiting = cooldown.seconds > 0;

  return (
    <Button
      variant="outline"
      className="self-start tabular-nums"
      disabled={test.isPending || waiting}
      onClick={() => {
        test.mutate(undefined, {
          onSuccess: () => {
            cooldown.start(testCooldownSeconds);
            toast.success(
              "Test notification in 10 seconds. Lock your phone or switch apps to see it.",
            );
          },
          onError: (error) => {
            const retryAfter = retryAfterSeconds(error);

            if (retryAfter !== null) {
              cooldown.start(retryAfter);
            }

            toast.error(errorMessage(error));
          },
        });
      }}
    >
      {test.isPending ? <Spinner /> : null}
      {waiting ? `Send test (${cooldown.seconds}s)` : "Send test"}
    </Button>
  );
}
