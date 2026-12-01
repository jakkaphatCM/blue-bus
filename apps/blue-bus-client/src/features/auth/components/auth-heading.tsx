import { type ReactNode } from "react";

export function AuthHeading({ title, subtitle }: { title: ReactNode; subtitle?: ReactNode }) {
  return (
    <div className="flex flex-col gap-1.5">
      <h1 className="text-title font-bold">{title}</h1>
      {subtitle ? <p className="text-lead leading-relaxed text-muted">{subtitle}</p> : null}
    </div>
  );
}
