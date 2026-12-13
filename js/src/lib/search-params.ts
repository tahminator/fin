export function hideSearchParams(hide: string[], range?: string): URLSearchParams {
  const params = new URLSearchParams(range === undefined ? {} : { range });

  for (const accountId of hide) {
    params.append("hide", accountId);
  }

  return params;
}
