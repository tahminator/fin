import type { ReactNode } from "react";

import { LoadingRegion } from "@/components/skeletons";
import { Card, CardContent } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";

export const mapHeight = "h-[44svh] min-h-64";

export function MapSkeleton() {
  return (
    <LoadingRegion label="Loading map">
      <Skeleton className={`${mapHeight} w-full rounded-none`} />
    </LoadingRegion>
  );
}

export function MapCard({ children, footer }: { children: ReactNode; footer: ReactNode }) {
  return (
    <Card className="pt-0">
      {children}
      <CardContent className="flex flex-col gap-3">{footer}</CardContent>
    </Card>
  );
}

export function MapNote({ children }: { children: ReactNode }) {
  return <p className="text-center type-footnote text-muted-foreground">{children}</p>;
}
