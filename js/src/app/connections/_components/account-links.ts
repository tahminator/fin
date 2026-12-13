export function accountPath(accountId: string): string {
  return `/connections/accounts/${accountId}`;
}

export function accountCardPath(accountId: string): string {
  return `/connections/accounts/${accountId}/card`;
}

export function accountTransactionPath(accountId: string, transactionId: string): string {
  return `/connections/accounts/${accountId}/transactions/${transactionId}`;
}
