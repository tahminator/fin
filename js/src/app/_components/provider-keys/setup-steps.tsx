import type { ReactNode } from "react";

export function SetupSteps({ children }: { children: ReactNode }) {
  return (
    <ol className="flex list-decimal flex-col gap-4 pl-5 marker:font-semibold marker:text-primary">
      {children}
    </ol>
  );
}

interface SetupStepProps {
  title: string;
  children: ReactNode;
}

export function SetupStep({ title, children }: SetupStepProps) {
  return (
    <li className="pl-1">
      <p className="type-subheadline font-semibold">{title}</p>
      <div className="mt-0.5 flex flex-col gap-2 type-subheadline text-muted-foreground">
        {children}
      </div>
    </li>
  );
}

export function ExternalLink({ href, children }: { href: string; children: ReactNode }) {
  return (
    <a
      href={href}
      target="_blank"
      rel="noopener noreferrer"
      className="font-medium text-primary underline-offset-3 hover:underline"
    >
      {children}
    </a>
  );
}

export function InlineCode({ children }: { children: ReactNode }) {
  return <code className="rounded-md bg-fill px-1 type-footnote text-foreground">{children}</code>;
}
