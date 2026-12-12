import { z } from "zod";

const problemSchema = z.object({
  status: z.number().optional(),
  title: z.string().optional(),
  detail: z.string().optional(),
});

export function problemStatus(error: unknown): number | null {
  const problem = problemSchema.safeParse(error);

  return problem.data?.status ?? null;
}

export function errorMessage(error: unknown): string {
  const problem = problemSchema.safeParse(error);
  const message = problem.data?.detail ?? problem.data?.title;

  if (message !== undefined && message.length > 0) {
    return message;
  }

  if (error instanceof Error) {
    return error.message;
  }

  return "Something went wrong.";
}

interface Problem {
  status?: number;
  title?: string;
  detail?: string;
}

export class ProblemError extends Error {
  readonly status: number | undefined;
  readonly detail: string | undefined;
  readonly retryAfter: number | null;

  constructor(problem: Problem, retryAfter: number | null) {
    super(problem.detail ?? problem.title ?? "Request failed");
    this.name = "ProblemError";
    this.status = problem.status;
    this.detail = problem.detail;
    this.retryAfter = retryAfter;
  }
}

export function retryAfterSeconds(error: unknown): number | null {
  return error instanceof ProblemError ? error.retryAfter : null;
}
