import { useState } from "react";
import { toast } from "sonner";

const copiedMs = 1500;

export function useCopy(text: string, fallback: string) {
  const [copied, setCopied] = useState(false);

  const copy = async () => {
    try {
      await navigator.clipboard.writeText(text);
      setCopied(true);
      setTimeout(() => {
        setCopied(false);
      }, copiedMs);
    } catch {
      toast.error(fallback);
    }
  };

  return { copied, copy };
}
