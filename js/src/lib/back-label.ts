const tabTitles: Partial<Record<string, string>> = {
  "": "Home",
  transactions: "Transactions",
  budgets: "Budgets",
  investments: "Investments",
  connections: "Connections",
};

export function tabTitle(pathname: string): string {
  return tabTitles[pathname.split("/")[1] ?? ""] ?? "Back";
}
