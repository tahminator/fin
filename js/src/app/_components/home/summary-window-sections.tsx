import { CashFlowSection } from "@/app/_components/home/cash-flow-section";
import { CategorySpendingSection } from "@/app/_components/home/category-spending-section";
import { useSummaryRange } from "@/app/_hooks/use-summary-range";
import { RangePicker } from "@/components/range-picker";
import { summaryRanges } from "@/lib/summary-range";

export function SummaryWindowSections({ excludeAccountId }: { excludeAccountId: string[] }) {
  const range = useSummaryRange();

  return (
    <>
      <RangePicker options={summaryRanges} range={range} />
      <CashFlowSection excludeAccountId={excludeAccountId} range={range} />
      <CategorySpendingSection excludeAccountId={excludeAccountId} range={range} />
    </>
  );
}
