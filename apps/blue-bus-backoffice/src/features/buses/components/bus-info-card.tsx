"use client";

import { useTranslations } from "next-intl";
import { useState, type ReactNode } from "react";
import { Button } from "@/components/button";
import { cn } from "@/lib/utils";
import type { BusDetail } from "../types";
import { BusFormDialog } from "./bus-form-dialog";
import { BusTypeBadge } from "./bus-type-badge";

function Fact({
  label,
  className,
  children,
}: {
  label: string;
  className?: string;
  children: ReactNode;
}) {
  return (
    <div
      className={cn("grid grid-cols-[4.375rem_1fr] gap-3.5 md:grid-cols-[6.875rem_1fr]", className)}
    >
      <dt className="text-muted">{label}</dt>
      <dd className="leading-normal font-medium wrap-anywhere">{children}</dd>
    </div>
  );
}

/** "ข้อมูลรถ": plate and type, editable at any time ("แก้ไข"). */
export function BusInfoCard({ bus }: { bus: BusDetail }) {
  const t = useTranslations("buses.info");
  const [editing, setEditing] = useState(false);

  return (
    <section
      data-testid="bus-info-card"
      aria-labelledby="bus-info-title"
      className="flex flex-col gap-3 rounded-card border border-line bg-surface p-4 lg:p-5"
    >
      <div className="flex items-center justify-between gap-3">
        <h2 id="bus-info-title" className="text-base font-semibold">
          {t("title")}
        </h2>
        <Button
          intent="outline"
          size="sm"
          data-testid="bus-edit-info"
          onClick={() => {
            setEditing(true);
          }}
        >
          {t("edit")}
        </Button>
      </div>
      <dl className="flex flex-col gap-2 text-sm">
        {/* The heading already shows the plate; the narrow screen keeps only the type. */}
        <Fact label={t("plate")} className="max-md:hidden">
          {bus.plate}
        </Fact>
        <Fact label={t("type")}>
          <BusTypeBadge type={bus.type} testId="bus-type" />
        </Fact>
      </dl>
      {editing ? (
        <BusFormDialog
          mode="edit"
          bus={bus}
          onClose={() => {
            setEditing(false);
          }}
          onSaved={() => {
            setEditing(false);
          }}
        />
      ) : null}
    </section>
  );
}
