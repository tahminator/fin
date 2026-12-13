import { LoadingRegion, RangePickerSkeleton } from "@/components/skeletons";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";

export function ActivityContentSkeleton() {
  return (
    <LoadingRegion label="Loading cash flow and spending">
      <div className="grid grid-cols-3 gap-4">
        <div className="col-span-2 flex flex-col gap-2">
          <div className="flex flex-col gap-1.5">
            <Skeleton className="h-3 w-16" />
            <div className="flex gap-2">
              <Skeleton className="h-4 w-18" />
              <Skeleton className="h-4 w-18" />
            </div>
          </div>
          <Skeleton className="h-28 w-full rounded-xl" />
          <div className="flex justify-between pl-8">
            <Skeleton className="h-3 w-10" />
            <Skeleton className="h-3 w-10" />
          </div>
        </div>
        <div className="flex min-w-0 flex-col gap-2">
          <div className="flex flex-col gap-1.5">
            <Skeleton className="h-3 w-14" />
            <Skeleton className="h-4 w-18" />
          </div>
          <div className="flex h-28 items-center justify-center">
            <Skeleton className="aspect-square h-full rounded-full" />
          </div>
        </div>
      </div>
    </LoadingRegion>
  );
}

export function ActivityCardSkeleton() {
  return (
    <Card>
      <CardHeader>
        <CardTitle>Cash flow & spending</CardTitle>
      </CardHeader>
      <CardContent className="flex flex-col gap-4">
        <ActivityContentSkeleton />
        <RangePickerSkeleton />
      </CardContent>
    </Card>
  );
}
