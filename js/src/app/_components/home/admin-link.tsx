import { ShieldIcon } from "lucide-react";
import { Link } from "react-router";

import { Button } from "@/components/ui/button";
import { useMe } from "@/lib/queries/me";

export function AdminLink() {
  const me = useMe();

  if (me.data?.isAdmin !== true) {
    return null;
  }

  return (
    <div className="flex justify-center">
      <Button variant="ghost" size="sm" asChild>
        <Link to="/admin">
          <ShieldIcon />
          Admin
        </Link>
      </Button>
    </div>
  );
}
