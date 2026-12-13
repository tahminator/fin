export function hideSearchParams(hide: string[]): URLSearchParams {
  const params = new URLSearchParams();

  for (const accountId of hide) {
    params.append("hide", accountId);
  }

  return params;
}
