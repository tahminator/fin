import { useSearchParams } from "react-router";

import { parseSummaryRange } from "@/lib/summary-range";
import type { SummaryRange } from "@/lib/summary-range";

export function useSummaryRange(): SummaryRange {
  const [searchParams] = useSearchParams();

  return parseSummaryRange(searchParams.get("range"));
}
