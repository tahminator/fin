export function accountPath(accountId: string): string {
  return `/connections/accounts/${accountId}`;
}

export function accountEditPath(accountId: string): string {
  return `/connections/accounts/${accountId}/edit`;
}

export function accountEditCardPath(accountId: string): string {
  return `/connections/accounts/${accountId}/edit/card`;
}

export function accountTransactionPath(accountId: string, transactionId: string): string {
  return `/connections/accounts/${accountId}/transactions/${transactionId}`;
}
