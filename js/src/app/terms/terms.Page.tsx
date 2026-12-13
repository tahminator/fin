import { TermsText } from "@/app/_components/terms-text";
import { PageHeader } from "@/components/page-header";
import { Card, CardContent } from "@/components/ui/card";

export function TermsPage() {
  return (
    <>
      <PageHeader title="Terms" />
      <Card>
        <CardContent>
          <TermsText />
        </CardContent>
      </Card>
    </>
  );
}
