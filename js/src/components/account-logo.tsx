import { useState } from "react";

import { AccountIcon } from "@/components/account-icon";
import { InstitutionLogo } from "@/components/institution-logo";
import { supportsCardArt } from "@/lib/card-art";
import type { Account } from "@/lib/types/api";
import { cn } from "@/lib/utils";

type AccountLogoAccount = Pick<Account, "cardArtUrl" | "institutionLogoUrl" | "subtype" | "type">;

const sizes = {
  md: { card: "w-10 rounded-[3px]", round: "size-8" },
  lg: { card: "w-20 rounded-md", round: "size-20" },
} as const;

interface AccountLogoProps {
  account: AccountLogoAccount;
  size?: keyof typeof sizes;
}

export function AccountLogo({ account, size = "md" }: AccountLogoProps) {
  const [failedCardArtUrl, setFailedCardArtUrl] = useState<string | null>(null);
  const { cardArtUrl } = account;

  if (supportsCardArt(account) && cardArtUrl !== null && cardArtUrl !== failedCardArtUrl) {
    return (
      <img
        src={cardArtUrl}
        alt=""
        loading="lazy"
        className={cn("aspect-[1.586] shrink-0 object-cover", sizes[size].card)}
        onError={() => {
          setFailedCardArtUrl(cardArtUrl);
        }}
      />
    );
  }

  if (account.institutionLogoUrl !== null) {
    return <InstitutionLogo url={account.institutionLogoUrl} className={sizes[size].round} />;
  }

  return (
    <span
      className={cn(
        "flex shrink-0 items-center justify-center rounded-full bg-muted text-muted-foreground",
        sizes[size].round,
      )}
    >
      <AccountIcon account={{ ...account, cardArtUrl: null }} className="size-1/2" />
    </span>
  );
}
