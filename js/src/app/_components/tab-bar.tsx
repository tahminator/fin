import {
  ChartLineIcon,
  HouseIcon,
  LandmarkIcon,
  PiggyBankIcon,
  ReceiptTextIcon,
} from "lucide-react";
import { ViewTransition } from "react";
import type { ReactNode } from "react";
import { NavLink, useMatch } from "react-router";

import { Badge } from "@/components/ui/badge";
import { useNotifications } from "@/lib/queries/notifications";
import { cn } from "@/lib/utils";

function CountBadge({ count }: { count: number }) {
  if (count === 0) {
    return null;
  }

  return (
    <Badge
      variant="destructive"
      className="absolute -right-2.5 -bottom-1.5 h-4.5 min-w-4.5 bg-destructive px-1 type-caption2 text-white"
    >
      {count}
    </Badge>
  );
}

interface TabItemProps {
  to: "/" | "/transactions" | "/budgets" | "/investments" | "/connections";
  label: string;
  icon: ReactNode;
  badge?: ReactNode;
}

function TabItem({ to, label, icon, badge }: TabItemProps) {
  const spendingDetail = useMatch("/spending/*") !== null;
  const subscriptionDetail = useMatch("/subscriptions/*") !== null;
  const homeDetail = (spendingDetail || subscriptionDetail) && to === "/";

  return (
    <NavLink
      to={to}
      end={to === "/"}
      aria-label={label}
      className={({ isActive }) =>
        cn(
          "relative isolate flex min-h-13.5 flex-1 items-center justify-center rounded-full transition-[color,transform] duration-150 outline-none focus-visible:ring-4 focus-visible:ring-ring/35 active:scale-[0.94] motion-reduce:transition-none motion-reduce:active:scale-100",
          isActive || homeDetail ? "text-primary" : "text-foreground",
        )
      }
    >
      {({ isActive }) => (
        <>
          {isActive || homeDetail ? (
            <ViewTransition name="tab-indicator" share="tab-indicator">
              <span aria-hidden="true" className="absolute inset-0 -z-10 rounded-full bg-fill" />
            </ViewTransition>
          ) : null}
          <span className="relative flex">
            {icon}
            {badge}
          </span>
        </>
      )}
    </NavLink>
  );
}

export function TabBar() {
  const notifications = useNotifications();
  const items = notifications.data?.items ?? [];
  const reauthCount = items.filter((item) => item.reauth !== undefined).length;
  const budgetCount = items.filter((item) => item.budget !== undefined).length;

  return (
    <div className="pointer-events-none fixed inset-x-0 bottom-0 z-30 flex justify-center px-6 pb-[max(calc(env(safe-area-inset-bottom)-0.5rem),1rem)]">
      <nav
        aria-label="Primary"
        className="pointer-events-auto flex w-full max-w-sm gap-1 rounded-full glass p-1"
      >
        <TabItem to="/" label="Home" icon={<HouseIcon className="size-6" />} />
        <TabItem
          to="/transactions"
          label="Transactions"
          icon={<ReceiptTextIcon className="size-6" />}
        />
        <TabItem
          to="/budgets"
          label="Budgets"
          icon={<PiggyBankIcon className="size-6" />}
          badge={<CountBadge count={budgetCount} />}
        />
        <TabItem
          to="/investments"
          label="Investments"
          icon={<ChartLineIcon className="size-6" />}
        />
        <TabItem
          to="/connections"
          label="Connections"
          icon={<LandmarkIcon className="size-6" />}
          badge={<CountBadge count={reauthCount} />}
        />
      </nav>
    </div>
  );
}
