import { DeleteAccountDialog } from "@/app/_components/delete-account/delete-account-dialog";
import { SignOutButton } from "@/app/_components/sign-out-button";
import { TermsText } from "@/app/_components/terms-text";
import { ThemeToggle } from "@/app/_components/theme-provider";
import { FormError } from "@/components/form-error";
import { PageHeader } from "@/components/page-header";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Spinner } from "@/components/ui/spinner";
import { useAcceptTerms } from "@/lib/queries/me";

export function TermsAcceptance() {
  const accept = useAcceptTerms();

  return (
    <div className="flex min-h-dvh flex-col">
      <header className="pt-[env(safe-area-inset-top)]">
        <div className="mx-auto flex h-13.5 max-w-2xl items-center justify-end px-4">
          <div className="flex items-center rounded-full glass-sm">
            <ThemeToggle />
            <SignOutButton />
          </div>
        </div>
      </header>
      <main className="mx-auto flex w-full max-w-2xl flex-1 flex-col gap-6 px-4 pt-1 pb-[calc(env(safe-area-inset-bottom)+2rem)]">
        <PageHeader title="Terms" />
        <p className="px-1 type-body text-muted-foreground">
          Read and accept these terms to use fin.
        </p>
        <Card>
          <CardContent>
            <TermsText />
          </CardContent>
        </Card>
        {accept.isError ? (
          <FormError title="Couldn’t save your answer" error={accept.error} />
        ) : null}
        <Button
          disabled={accept.isPending}
          onClick={() => {
            accept.mutate({});
          }}
        >
          {accept.isPending ? <Spinner /> : null}I agree
        </Button>
        <p className="px-1 text-center type-footnote text-muted-foreground">
          Don’t agree? You can delete your account and everything in it instead.
        </p>
        <DeleteAccountDialog subtle />
      </main>
    </div>
  );
}
