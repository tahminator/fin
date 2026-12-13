import { useVersion } from "@/lib/queries/version";

export function AppVersion() {
  const version = useVersion().data?.version;

  if (version === undefined || version === null) {
    return null;
  }

  return <p className="mt-auto text-center type-footnote text-muted-foreground">{version}</p>;
}
