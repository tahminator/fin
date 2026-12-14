import { CreditCardIcon } from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";

import { CardArtResults } from "@/app/connections/_components/card-art-results";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { cardSearchName } from "@/lib/card-art";
import { errorMessage } from "@/lib/errors";
import { useSelectCardArt } from "@/lib/queries/card-art";
import type { Account } from "@/lib/types/api";

function CurrentCardArt({ url }: { url: string | null }) {
  return (
    <div className="flex items-center gap-3 rounded-[26px] bg-card p-3">
      {url === null ? (
        <span className="flex aspect-[1.586] w-20 items-center justify-center rounded-lg bg-muted text-muted-foreground">
          <CreditCardIcon className="size-5" aria-hidden="true" />
        </span>
      ) : (
        <img src={url} alt="" className="aspect-[1.586] w-20 rounded-lg object-contain" />
      )}
      <p className="type-subheadline text-muted-foreground">
        {url === null ? "Showing the default icon" : "Current card"}
      </p>
    </div>
  );
}

function cardArtDescription(account: Account): string {
  if (account.cardArtSource === "selected") {
    return "You picked this card. Search to choose a different one.";
  }

  if (account.cardArtSource === null) {
    return "This card is matched on the next sync. You can also pick it yourself now.";
  }

  return account.cardArtUrl === null
    ? "No matching card was found automatically. Search for yours below."
    : "Matched automatically from the account name. Wrong card? Pick another.";
}

interface CardArtPickerProps {
  account: Account;
  onDone: () => void;
}

export function CardArtPicker({ account, onDone }: CardArtPickerProps) {
  const [query, setQuery] = useState(() => cardSearchName(account));
  const select = useSelectCardArt();

  const save = async (cardId: string | null) => {
    try {
      await select.mutateAsync({ params: { path: { accountId: account.id } }, body: { cardId } });
    } catch (error: unknown) {
      toast.error(errorMessage(error));
    }
  };

  const choose = (cardId: string | null) => {
    void save(cardId);
    onDone();
  };

  return (
    <div className="flex flex-col gap-4">
      <p className="px-1 type-subheadline text-muted-foreground">{cardArtDescription(account)}</p>
      <CurrentCardArt url={account.cardArtUrl} />
      <form
        className="flex gap-2"
        onSubmit={(event) => {
          event.preventDefault();

          const value = new FormData(event.currentTarget).get("query");

          if (document.activeElement instanceof HTMLElement) {
            document.activeElement.blur();
          }

          setQuery(typeof value === "string" ? value.trim() : "");
        }}
      >
        <Input
          name="query"
          type="search"
          defaultValue={query}
          placeholder="Card name"
          aria-label="Card name"
          enterKeyHint="search"
        />
        <Button type="submit" variant="outline">
          Search
        </Button>
      </form>
      <CardArtResults query={query} selectedCardId={account.cardArtId} onChoose={choose} />
      {account.cardArtUrl === null ? null : (
        <Button
          variant="ghost"
          onClick={() => {
            choose(null);
          }}
        >
          Use the default icon instead
        </Button>
      )}
    </div>
  );
}
