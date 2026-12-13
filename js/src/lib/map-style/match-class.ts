import type { ExpressionSpecification } from "maplibre-gl";

type ClassLabel = string | string[];

type ClassCase<Output> = readonly [ClassLabel, Output];

export function matchClass<Output extends string | number>(
  cases: readonly ClassCase<Output>[],
  fallback: Output,
): ExpressionSpecification {
  const [first, ...rest] = cases;

  if (first === undefined) {
    return ["literal", fallback];
  }

  return ["match", ["get", "class"], first[0], first[1], ...rest.flat(), fallback];
}
