import { TextField } from "@/components/text-field";
import { connectionLimit } from "@/lib/connection-limit";

export function ConnectionsLinkedField({ defaultValue }: { defaultValue: number }) {
  return (
    <TextField
      label="Banks linked"
      name="connectionsLinked"
      type="number"
      inputMode="numeric"
      min={0}
      max={10_000}
      step={1}
      defaultValue={defaultValue}
      required
      hint={`Every bank this user has linked, including removed ones. Plaid’s Trial plan allows ${connectionLimit}. Linking a bank adds 1; removing one never subtracts.`}
    />
  );
}
