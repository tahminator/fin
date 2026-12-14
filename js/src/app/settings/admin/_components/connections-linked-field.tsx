import { TextField } from "@/components/text-field";
import { connectionLimit } from "@/lib/connection-limit";

export function ConnectionsLinkedField({ defaultValue }: { defaultValue: number }) {
  return (
    <TextField
      label="Connections"
      name="connectionsLinked"
      type="number"
      inputMode="numeric"
      min={0}
      max={10_000}
      step={1}
      defaultValue={defaultValue}
      required
      hint={`Every connection this user has made, including removed ones. Plaid’s Trial plan allows ${connectionLimit}. Adding a connection adds 1; removing one never subtracts.`}
    />
  );
}
