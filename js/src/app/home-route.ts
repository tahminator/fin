import type { RouteObject } from "react-router";

import { CategoryPage } from "@/app/categories/category.Page";
import { HomePage } from "@/app/home.Page";
import { TransactionDetailPage } from "@/app/transactions/transaction-detail.Page";

export const homeRoute: RouteObject = {
  path: "/",
  Component: HomePage,
  children: [
    {
      path: "categories/:category",
      Component: CategoryPage,
      children: [{ path: ":transactionId", Component: TransactionDetailPage }],
    },
  ],
};
