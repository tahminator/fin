import { useLocation } from "react-router";
import { z } from "zod";

const backLabelState = z.object({ backLabel: z.string() });

export function useBackLabel(fallback: string): string {
  const location = useLocation();
  const state = backLabelState.safeParse(location.state);

  return state.success ? state.data.backLabel : fallback;
}
