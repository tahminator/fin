import { Link } from "react-router";

import { useVersion } from "@/lib/queries/version";

export function SettingsFooter() {
  const version = useVersion().data?.version;

  return (
    <div className="flex flex-col items-center gap-1 px-1 text-center type-footnote text-muted-foreground">
      <Link to="/terms" className="font-medium text-primary">
        Terms you accepted
      </Link>
      {version === undefined || version === null ? null : <p>{version}</p>}
    </div>
  );
}
