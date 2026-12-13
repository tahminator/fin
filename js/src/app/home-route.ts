import type { RouteObject } from "react-router";

import { HomePage } from "@/app/home.Page";
import { CategoryPage } from "@/app/spending/category.Page";
import { SpendingPage } from "@/app/spending/spending.Page";
import { SubscriptionPage } from "@/app/subscriptions/subscription.Page";
import { SubscriptionsPage } from "@/app/subscriptions/subscriptions.Page";
import { TransactionDetailPage } from "@/app/transactions/transaction-detail.Page";

export const homeRoute: RouteObject = {
  path: "/",
  Component: HomePage,
  children: [
    {
      path: "spending",
      Component: SpendingPage,
      children: [
        {
          path: ":category",
          Component: CategoryPage,
          children: [{ path: ":transactionId", Component: TransactionDetailPage }],
        },
      ],
    },
    {
      path: "subscriptions",
      Component: SubscriptionsPage,
      children: [
        {
          path: ":subscriptionId",
          Component: SubscriptionPage,
          children: [{ path: ":transactionId", Component: TransactionDetailPage }],
        },
      ],
    },
  ],
};
