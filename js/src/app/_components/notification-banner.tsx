import { PiggyBankIcon, TriangleAlertIcon } from "lucide-react";
import { Link } from "react-router";

import { Alert, AlertAction, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { formatCategory, formatMoney } from "@/lib/format";
import { useNotifications } from "@/lib/queries/notifications";
import type { BudgetNotification, ReauthNotification } from "@/lib/types/api";

function ReauthAlert({ items }: { items: ReauthNotification[] }) {
  return (
    <Alert variant="destructive">
      <TriangleAlertIcon />
      <AlertTitle>Sign-in needed</AlertTitle>
      <AlertDescription>
        {items.map((item) => (
          <p key={item.connectionId}>
            <strong>{item.institutionName}</strong> needs you to sign in again
          </p>
        ))}
      </AlertDescription>
      <AlertAction>
        <Button size="sm" variant="outline" asChild>
          <Link to="/connections">Fix</Link>
        </Button>
      </AlertAction>
    </Alert>
  );
}

function overAmount(budget: BudgetNotification): string {
  return formatMoney((Number(budget.spent) - Number(budget.amount)).toFixed(4), budget.currency);
}

function BudgetAlert({ items }: { items: BudgetNotification[] }) {
  return (
    <Alert variant="destructive">
      <PiggyBankIcon />
      <AlertTitle>Over budget</AlertTitle>
      <AlertDescription>
        {items.map((item) => (
          <p key={item.budgetId}>
            <strong>{formatCategory(item.category)}</strong> is {overAmount(item)} over its{" "}
            {item.period} budget
          </p>
        ))}
      </AlertDescription>
      <AlertAction>
        <Button size="sm" variant="outline" asChild>
          <Link to="/budgets">View</Link>
        </Button>
      </AlertAction>
    </Alert>
  );
}

export function NotificationBanner() {
  const notifications = useNotifications();

  if (!notifications.isSuccess) {
    return null;
  }

  const reauth = notifications.data.items.flatMap((item) => item.reauth ?? []);
  const budgets = notifications.data.items.flatMap((item) => item.budget ?? []);

  return (
    <>
      {reauth.length === 0 ? null : <ReauthAlert items={reauth} />}
      {budgets.length === 0 ? null : <BudgetAlert items={budgets} />}
    </>
  );
}
