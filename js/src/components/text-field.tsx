import { useId } from "react";
import type { ComponentProps, ReactNode } from "react";

import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";

interface TextFieldProps extends Omit<ComponentProps<typeof Input>, "id"> {
  label: string;
  hint?: ReactNode;
}

export function TextField({ label, hint, ...props }: TextFieldProps) {
  const id = useId();
  const hintId = `${id}-hint`;

  return (
    <div className="flex flex-col gap-2">
      <Label htmlFor={id}>{label}</Label>
      <Input id={id} aria-describedby={hint === undefined ? undefined : hintId} {...props} />
      {hint === undefined ? null : (
        <p id={hintId} className="type-footnote text-muted-foreground">
          {hint}
        </p>
      )}
    </div>
  );
}
