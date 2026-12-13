import type { RouteObject } from "react-router";

import { HomePage } from "@/app/home.Page";
import { CategoryPage } from "@/app/spending/category.Page";
import { SpendingPage } from "@/app/spending/spending.Page";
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
  ],
};
