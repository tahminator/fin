import { ListIcon, MapIcon } from "lucide-react";
import { Link, useSearchParams } from "react-router";

import { Button } from "@/components/ui/button";

export function TransactionsViewToggle({ view }: { view: "list" | "map" }) {
  const [searchParams] = useSearchParams();
  const params = new URLSearchParams(searchParams);

  if (view === "map") {
    params.delete("view");
  } else {
    params.set("view", "map");
  }

  return (
    <Button variant="outline" size="icon-sm" asChild>
      <Link
        to={{ search: params.toString() }}
        replace
        aria-label={view === "map" ? "Show list" : "Show map"}
      >
        {view === "map" ? <ListIcon /> : <MapIcon />}
      </Link>
    </Button>
  );
}
