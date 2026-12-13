import { CreditCardIcon } from "lucide-react";
import { useState } from "react";
import { Link } from "react-router";

import { accountSubtitle } from "@/app/connections/_components/account-labels";
import { accountEditPath } from "@/app/connections/_components/account-links";
import { AccountLogo } from "@/components/account-logo";
import { supportsCardArt } from "@/lib/card-art";
import type { Account } from "@/lib/types/api";

function HeroCardArt({ url }: { url: string | null }) {
  const [failedUrl, setFailedUrl] = useState<string | null>(null);

  if (url === null || url === failedUrl) {
    return (
      <span className="flex aspect-[1.586] w-full items-center justify-center rounded-xl bg-secondary text-muted-foreground shadow-lg">
        <CreditCardIcon className="size-10" aria-hidden="true" />
      </span>
    );
  }

  return (
    <img
      src={url}
      alt=""
      className="aspect-[1.586] w-full rounded-xl object-cover shadow-lg"
      onError={() => {
        setFailedUrl(url);
      }}
    />
  );
}

function HeroArtwork({ account }: { account: Account }) {
  if (supportsCardArt(account)) {
    return (
      <Link
        to={accountEditPath(account.id)}
        aria-label="Edit account"
        className="w-3/5 max-w-72 transition-transform active:scale-[0.98]"
      >
        <HeroCardArt url={account.cardArtUrl} />
      </Link>
    );
  }

  return <AccountLogo account={account} size="lg" />;
}

export function AccountHero({ account }: { account: Account }) {
  return (
    <header className="flex flex-col items-center gap-4 px-4 pt-2 text-center">
      <HeroArtwork account={account} />
      <div className="flex max-w-full min-w-0 flex-col gap-1">
        <h1 className="type-title1 font-bold break-words">{account.displayName}</h1>
        <p className="type-subheadline text-muted-foreground">{accountSubtitle(account)}</p>
      </div>
    </header>
  );
}
