export interface TransactionSearch {
  search?: string;
  from?: string;
  to?: string;
  minAmount?: string;
  maxAmount?: string;
}

export const transactionSearchKeys = ["search", "from", "to", "minAmount", "maxAmount"] as const;

const datePattern = /^\d{4}-\d{2}-\d{2}$/u;
const amountPattern = /^\d+(?:\.\d{1,2})?$/u;

export function cleanAmount(value: string): string {
  return value.replaceAll(/[$,\s]/gu, "");
}

function valid(key: (typeof transactionSearchKeys)[number], value: string): boolean {
  if (key === "search") {
    return value.trim() !== "";
  }

  if (key === "from" || key === "to") {
    return datePattern.test(value);
  }

  return amountPattern.test(value);
}

export function readTransactionSearch(params: URLSearchParams): TransactionSearch {
  const search: TransactionSearch = {};

  for (const key of transactionSearchKeys) {
    const value = params.get(key);

    if (value !== null && valid(key, value)) {
      search[key] = value;
    }
  }

  return search;
}

export function isSearching(search: TransactionSearch): boolean {
  return Object.keys(search).length > 0;
}
