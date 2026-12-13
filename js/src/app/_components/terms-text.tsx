import { ExternalLink } from "@/app/_components/provider-keys/setup-steps";

export function TermsText() {
  return (
    <div className="flex flex-col gap-4 type-body">
      <p>
        fin runs on a server kept by its operator. To show you your money, the operator runs fin
        with the Plaid client ID and secret you enter, and your Alpaca keys if you add them.
      </p>
      <p className="font-semibold">
        The operator uses your Plaid keys and data only to run fin for you, never for anything else.
      </p>
      <p>
        Running fin means fetching your banks, accounts, balances, transactions and investments
        through your keys, storing them, and showing them to you in the app and in apps you connect
        to fin. Your keys and data are not sold, shared, or used for the operator’s own purposes.
      </p>
      <p>
        The bank access tokens fin gets from Plaid are encrypted before they are stored. Encryption
        of the Plaid and Alpaca secrets you give fin is on the way.
      </p>
      <p>
        You can cut fin off at any time by rotating your Plaid secret under Developers → Keys in the{" "}
        <ExternalLink href="https://dashboard.plaid.com/developers/keys">
          Plaid dashboard
        </ExternalLink>
        . fin can no longer reach Plaid once the old secret stops working. You can also ask the
        operator to remove your account and all of its data.
      </p>
    </div>
  );
}
