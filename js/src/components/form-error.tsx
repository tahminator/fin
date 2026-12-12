import { CircleAlertIcon } from "lucide-react";

import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { errorMessage } from "@/lib/errors";

interface FormErrorProps {
  title: string;
  error: unknown;
}

export function FormError({ title, error }: FormErrorProps) {
  return (
    <Alert variant="destructive" className="bg-destructive/10">
      <CircleAlertIcon />
      <AlertTitle>{title}</AlertTitle>
      <AlertDescription>{errorMessage(error)}</AlertDescription>
    </Alert>
  );
}
