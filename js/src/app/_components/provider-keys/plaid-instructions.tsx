import { RedirectUri } from "@/app/_components/provider-keys/redirect-uri";
import {
  ExternalLink,
  InlineCode,
  SetupStep,
  SetupSteps,
} from "@/app/_components/provider-keys/setup-steps";

function PlaidKeySteps({ redirectUri }: { redirectUri: string }) {
  return (
    <>
      <SetupStep title="Create a Plaid account">
        <p>
          Sign up free at{" "}
          <ExternalLink href="https://dashboard.plaid.com/signup">dashboard.plaid.com</ExternalLink>{" "}
          and verify your email.
        </p>
      </SetupStep>
      <SetupStep title="Copy your keys">
        <p>
          Open Developers →{" "}
          <ExternalLink href="https://dashboard.plaid.com/developers/keys">Keys</ExternalLink>. Copy
          the <InlineCode>client_id</InlineCode> and one secret: Sandbox for test banks (sign in
          with <InlineCode>user_good</InlineCode> / <InlineCode>pass_good</InlineCode>) or
          Production for real banks.
        </p>
      </SetupStep>
      <SetupStep title="Allow fin’s redirect URI">
        <p>
          Open Developers →{" "}
          <ExternalLink href="https://dashboard.plaid.com/developers/api">API</ExternalLink>, add
          this exact URI under <strong>Allowed redirect URIs</strong>, then save.
        </p>
        <RedirectUri uri={redirectUri} />
        <p>
          Plaid requires HTTPS; <InlineCode>http://localhost</InlineCode> only works in Sandbox.
        </p>
      </SetupStep>
    </>
  );
}

function PlaidAccessSteps() {
  return (
    <>
      <SetupStep title="Get Production access for real banks">
        <p>
          Apply for the free <strong>Trial plan</strong> from the dashboard homepage or{" "}
          <ExternalLink href="https://dashboard.plaid.com/trial-plan">Trial plan page</ExternalLink>{" "}
          (10 free Production bank connections; older teams may have Limited Production instead), or
          pick Pay-as-you-go. Make sure <strong>Transactions</strong> and{" "}
          <strong>Investments</strong> are enabled.
        </p>
      </SetupStep>
      <SetupStep title="Unlock large OAuth banks">
        <p>
          If Chase, Capital One, Schwab or other large banks are missing or fail, complete the app
          display and company profile in the{" "}
          <ExternalLink href="https://dashboard.plaid.com/settings/company/compliance?tab=companyProfile">
            compliance center
          </ExternalLink>
          , then track approval on the{" "}
          <ExternalLink href="https://dashboard.plaid.com/settings/compliance/us-oauth-institutions">
            OAuth institutions page
          </ExternalLink>
          .
        </p>
      </SetupStep>
      <SetupStep title="Paste your keys below">
        <p>
          Choose the environment that matches your secret, then paste the client ID and secret. fin
          checks them with Plaid before saving. Switching to a different client ID or environment
          later requires removing your linked banks first.
        </p>
      </SetupStep>
    </>
  );
}

export function PlaidInstructions({ redirectUri }: { redirectUri: string }) {
  return (
    <SetupSteps>
      <PlaidKeySteps redirectUri={redirectUri} />
      <PlaidAccessSteps />
    </SetupSteps>
  );
}
