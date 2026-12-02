import { type ReactNode } from "react";

/** Welcome placeholder for an area home until its dashboard (ADB, SDB) lands. */
export function AreaHome({
  testId,
  greeting,
  subtitle,
  placeholder,
}: {
  testId: string;
  greeting: ReactNode;
  subtitle: ReactNode;
  placeholder: ReactNode;
}) {
  return (
    <div data-testid={testId} className="flex flex-1 flex-col gap-6">
      <div className="flex flex-col gap-1.5">
        <h1 className="text-[28px] leading-tight font-bold">{greeting}</h1>
        <p className="text-lead text-muted">{subtitle}</p>
      </div>
      <div className="flex min-h-60 flex-1 items-center justify-center rounded-card border-2 border-dashed border-divider p-6 text-center text-lead text-muted">
        {placeholder}
      </div>
    </div>
  );
}
