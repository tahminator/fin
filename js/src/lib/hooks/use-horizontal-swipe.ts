import { useRef } from "react";
import type { TouchEvent } from "react";

const edgeWidth = 32;
const minDistance = 48;
const dominance = 1.5;

interface Start {
  startX: number;
  startY: number;
}

export function useHorizontalSwipe(
  onLeft: (() => void) | undefined,
  onRight: (() => void) | undefined,
) {
  const start = useRef<Start | null>(null);

  return {
    onTouchStart: (event: TouchEvent<HTMLElement>) => {
      const touch = event.touches.item(0);

      start.current =
        event.touches.length === 1 && touch.clientX > edgeWidth
          ? { startX: touch.clientX, startY: touch.clientY }
          : null;
    },
    onTouchEnd: (event: TouchEvent<HTMLElement>) => {
      const from = start.current;
      const touch = event.changedTouches.item(0);

      start.current = null;

      if (from === null) {
        return;
      }

      const dx = touch.clientX - from.startX;
      const dy = touch.clientY - from.startY;

      if (Math.abs(dx) < minDistance || Math.abs(dx) < Math.abs(dy) * dominance) {
        return;
      }

      if (dx < 0) {
        onLeft?.();
      } else {
        onRight?.();
      }
    },
  };
}
