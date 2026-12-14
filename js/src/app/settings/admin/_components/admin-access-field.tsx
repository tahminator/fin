import { useId } from "react";

import { Checkbox } from "@/components/ui/checkbox";
import { Label } from "@/components/ui/label";

interface AdminAccessFieldProps {
  defaultChecked: boolean;
  locked: boolean;
}

export function AdminAccessField({ defaultChecked, locked }: AdminAccessFieldProps) {
  const id = useId();

  return (
    <div className="flex flex-col gap-2">
      <div className="flex items-center gap-3">
        <Checkbox id={id} name="isAdmin" defaultChecked={defaultChecked} disabled={locked} />
        <Label htmlFor={id}>Admin</Label>
      </div>
      <p className="type-footnote text-muted-foreground">
        {locked
          ? "You can’t remove your own admin access."
          : "Admins can add, edit and remove users."}
      </p>
    </div>
  );
}
