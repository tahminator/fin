import { toast } from "sonner";

export async function copyToClipboard(text: string, fallback: string): Promise<void> {
  try {
    await navigator.clipboard.writeText(text);
    toast.success("Copied");
  } catch {
    toast.error(fallback);
  }
}
