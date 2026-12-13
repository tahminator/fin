import { useContext, useState } from "react";
import type { ContextType, ReactNode } from "react";
import { UNSAFE_LocationContext, useOutlet } from "react-router";

type LocationContextValue = ContextType<typeof UNSAFE_LocationContext>;

interface Background {
  outlet: ReactNode;
  context: LocationContextValue;
}

export function useBackgroundOutlet(isOverlay: (pathname: string) => boolean) {
  const outlet = useOutlet();
  const context = useContext(UNSAFE_LocationContext);
  const [background, setBackground] = useState<Background | null>(null);
  const overlay = isOverlay(context.location.pathname);

  if (!overlay && background?.context.location.key !== context.location.key) {
    setBackground({ outlet, context });
  }

  if (!overlay) {
    return { background: { outlet, context }, overlay: null };
  }

  return { background, overlay: outlet };
}
