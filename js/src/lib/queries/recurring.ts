import { $api } from "@/lib/api/client";

export function useRecurring() {
  return $api.useQuery("get", "/api/recurring", {}, { select: (recurring) => recurring.items });
}
