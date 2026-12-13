import { ChevronRightIcon, CreditCardIcon } from "lucide-react";
import { Link } from "react-router";

import { accountEditCardPath } from "@/app/connections/_components/account-links";
import { ListRow, ListRowLabel, ListSection } from "@/components/list-section";
import type { Account } from "@/lib/types/api";

function CardThumbnail({ url }: { url: string | null }) {
  if (url === null) {
    return (
      <span className="flex aspect-[1.586] w-10 shrink-0 items-center justify-center rounded-[3px] bg-muted text-muted-foreground">
        <CreditCardIcon className="size-4" aria-hidden="true" />
      </span>
    );
  }

  return (
    <img src={url} alt="" className="aspect-[1.586] w-10 shrink-0 rounded-[3px] object-cover" />
  );
}

export function AccountEditLogoSection({ account }: { account: Account }) {
  return (
    <ListSection header="Logo">
      <ListRow className="p-0">
        <Link
          to={accountEditCardPath(account.id)}
          className="flex min-h-13 w-full items-center gap-3 px-4 py-2 active:bg-fill"
        >
          <CardThumbnail url={account.cardArtUrl} />
          <ListRowLabel title="Change logo" />
          <ChevronRightIcon className="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
        </Link>
      </ListRow>
    </ListSection>
  );
}
