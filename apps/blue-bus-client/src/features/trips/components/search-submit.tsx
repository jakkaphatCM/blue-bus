import { Button } from "@/components/button";
import { cn } from "@/lib/utils";

export interface SearchSubmitProps {
  label: string;
  /** A search is on its way (route change or first results load): spin and refuse a second submit. */
  busy: boolean;
  className?: string;
}

/** The search form's submit button, with a spinner while a search is running. */
export function SearchSubmit({ label, busy, className }: SearchSubmitProps) {
  return (
    <Button
      type="submit"
      size="lg"
      data-testid="search-submit"
      disabled={busy}
      aria-busy={busy || undefined}
      className={cn("text-base disabled:opacity-100 lg:h-auto lg:text-xl", className)}
    >
      {busy ? (
        <span
          aria-hidden="true"
          data-testid="search-submit-spinner"
          className="size-5 flex-none animate-spin rounded-full border-3 border-brand-foreground/35 border-t-brand-foreground motion-reduce:animate-none lg:size-6"
        />
      ) : null}
      {label}
    </Button>
  );
}
