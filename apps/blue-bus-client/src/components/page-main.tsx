import { type HTMLAttributes } from "react";
import { cn } from "@/lib/utils";

/** The single centered column every auth-sized page renders in. */
export function PageMain({ className, ...props }: HTMLAttributes<HTMLElement>) {
  return (
    <main
      className={cn("mx-auto flex w-full max-w-auth flex-1 flex-col gap-6 px-5 py-8", className)}
      {...props}
    />
  );
}
