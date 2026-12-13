import { toast } from "sonner";

import { AccountEditLogoSection } from "@/app/connections/_components/account-edit-logo-section";
import { ListRow, ListSection } from "@/components/list-section";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { supportsCardArt } from "@/lib/card-art";
import { errorMessage } from "@/lib/errors";
import { useSetAccountNickname } from "@/lib/queries/accounts";
import type { Account } from "@/lib/types/api";

const maxNicknameLength = 40;

interface AccountEditFormProps {
  account: Account;
  onDone: () => void;
}

export function AccountEditForm({ account, onDone }: AccountEditFormProps) {
  const setNickname = useSetAccountNickname();

  const save = async (nickname: string) => {
    try {
      await setNickname.mutateAsync({
        params: { path: { accountId: account.id } },
        body: { nickname },
      });
      onDone();
    } catch (error: unknown) {
      toast.error(errorMessage(error));
    }
  };

  return (
    <form
      className="flex flex-col gap-6"
      onSubmit={(event) => {
        event.preventDefault();

        const value = new FormData(event.currentTarget).get("nickname");

        void save(typeof value === "string" ? value : "");
      }}
    >
      <ListSection
        header="Nickname"
        footer={`Shown instead of the bank's name across fin. Leave empty to use “${account.name}”.`}
      >
        <ListRow>
          <Input
            name="nickname"
            defaultValue={account.nickname ?? ""}
            placeholder={account.name}
            aria-label="Nickname"
            maxLength={maxNicknameLength}
            autoComplete="off"
            enterKeyHint="done"
            className="h-auto rounded-none bg-transparent px-0 focus-visible:ring-0"
          />
        </ListRow>
      </ListSection>
      {supportsCardArt(account) ? <AccountEditLogoSection account={account} /> : null}
      <Button type="submit" size="lg" className="w-full" disabled={setNickname.isPending}>
        Save
      </Button>
    </form>
  );
}
