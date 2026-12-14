import { createMemoryRouter, createPath } from "react-router";
import type { Location } from "react-router";

import { AuthenticatedLayout } from "@/app/_components/authenticated-layout";
import { RootLayout } from "@/app/_components/root-layout";
import { connectionsRoute } from "@/app/connections/connections-route";
import { OAuthReturnPage } from "@/app/connections/oauth.Page";
import { homeRoute } from "@/app/home-route";
import { investmentsRoute } from "@/app/investments/investments-route";
import { LoginPage } from "@/app/login.Page";
import { transactionsRoute } from "@/app/transactions/transactions-route";
import { createQueryClient } from "@/lib/query-client";

export const queryClient = createQueryClient(() => {
  if (router.state.location.pathname === "/consent") {
    return;
  }

  queryClient.clear();

  void router.navigate("/login", { replace: true });
});

const { pathname, search, hash } = globalThis.location;

const movedPaths: Partial<Record<string, string>> = {
  "/keys": "/settings/keys",
  "/apps": "/settings/apps",
  "/admin": "/settings/admin",
};

export const router = createMemoryRouter(
  [
    {
      Component: RootLayout,
      children: [
        { path: "/login", Component: LoginPage },
        {
          path: "/consent",
          lazy: async () => {
            const { ConsentPage } = await import("@/app/consent/consent.Page");

            return { Component: ConsentPage };
          },
        },
        {
          Component: AuthenticatedLayout,
          children: [
            homeRoute,
            connectionsRoute,
            { path: "/connections/oauth", Component: OAuthReturnPage },
            transactionsRoute,
            {
              path: "/budgets",
              lazy: async () => {
                const { BudgetsPage } = await import("@/app/budgets/budgets.Page");

                return { Component: BudgetsPage };
              },
              children: [
                {
                  path: ":budgetId",
                  lazy: async () => {
                    const { BudgetPage } = await import("@/app/budgets/budget.Page");

                    return { Component: BudgetPage };
                  },
                  children: [
                    {
                      path: ":transactionId",
                      lazy: async () => {
                        const { TransactionDetailPage } =
                          await import("@/app/transactions/transaction-detail.Page");

                        return { Component: TransactionDetailPage };
                      },
                    },
                  ],
                },
              ],
            },
            investmentsRoute,
            {
              path: "/settings",
              lazy: async () => {
                const { SettingsPage } = await import("@/app/settings/settings.Page");

                return { Component: SettingsPage };
              },
              children: [
                {
                  path: "keys",
                  lazy: async () => {
                    const { KeysPage } = await import("@/app/settings/keys/keys.Page");

                    return { Component: KeysPage };
                  },
                },
                {
                  path: "apps",
                  lazy: async () => {
                    const { AppsPage } = await import("@/app/settings/apps/apps.Page");

                    return { Component: AppsPage };
                  },
                },
                {
                  path: "admin",
                  lazy: async () => {
                    const { AdminPage } = await import("@/app/settings/admin/admin.Page");

                    return { Component: AdminPage };
                  },
                },
              ],
            },
            {
              path: "/terms",
              lazy: async () => {
                const { TermsPage } = await import("@/app/terms/terms.Page");

                return { Component: TermsPage };
              },
            },
          ],
        },
      ],
    },
  ],
  { initialEntries: [`${movedPaths[pathname] ?? pathname}${search}${hash}`] },
);

const addressablePaths = new Set(["/consent", "/connections/oauth"]);

function syncAddressBar(location: Location) {
  const url = addressablePaths.has(location.pathname) ? createPath(location) : "/";

  if (url !== createPath(globalThis.location)) {
    globalThis.history.replaceState(null, "", url);
  }
}

syncAddressBar(router.state.location);

router.subscribe(({ location }) => {
  syncAddressBar(location);
});
