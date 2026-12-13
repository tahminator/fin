import type { RouteObject } from "react-router";

import { AccountPage } from "@/app/connections/accounts/account.Page";
import { AccountCardPage } from "@/app/connections/accounts/card.Page";
import { AccountTransactionPage } from "@/app/connections/accounts/transaction.Page";
import { ConnectionsPage } from "@/app/connections/connections.Page";

export const connectionsRoute: RouteObject = {
  path: "/connections",
  Component: ConnectionsPage,
  children: [
    {
      path: "accounts/:accountId",
      Component: AccountPage,
      children: [
        { path: "card", Component: AccountCardPage },
        { path: "transactions/:transactionId", Component: AccountTransactionPage },
      ],
    },
  ],
};
