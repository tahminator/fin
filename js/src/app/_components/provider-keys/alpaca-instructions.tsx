import { ExternalLink, SetupStep, SetupSteps } from "@/app/_components/provider-keys/setup-steps";

export function AlpacaInstructions() {
  return (
    <SetupSteps>
      <SetupStep title="Create an Alpaca account">
        <p>
          Sign up free at{" "}
          <ExternalLink href="https://app.alpaca.markets/signup">app.alpaca.markets</ExternalLink>.
          No funding is needed; a Paper trading account is enough.
        </p>
      </SetupStep>
      <SetupStep title="Generate API keys">
        <p>
          Open the{" "}
          <ExternalLink href="https://app.alpaca.markets/dashboard/overview">
            dashboard
          </ExternalLink>
          , and in the <strong>API Keys</strong> panel click <strong>Generate New Keys</strong>.
        </p>
      </SetupStep>
      <SetupStep title="Copy both keys">
        <p>
          Copy the Key ID and the Secret Key. The secret is shown only once; regenerate the keys if
          you lose it.
        </p>
      </SetupStep>
      <SetupStep title="Paste your keys below">
        <p>
          The free Basic market data plan is enough, and there are no URLs to configure. fin checks
          the keys with Alpaca before saving.
        </p>
      </SetupStep>
    </SetupSteps>
  );
}
