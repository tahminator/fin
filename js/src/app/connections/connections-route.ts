import type { RouteObject } from "react-router";

import { AccountPage } from "@/app/connections/accounts/account.Page";
import { AccountEditCardPage } from "@/app/connections/accounts/edit-card.Page";
import { AccountEditPage } from "@/app/connections/accounts/edit.Page";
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
        {
          path: "edit",
          Component: AccountEditPage,
          children: [{ path: "card", Component: AccountEditCardPage }],
        },
        { path: "transactions/:transactionId", Component: AccountTransactionPage },
      ],
    },
  ],
};
