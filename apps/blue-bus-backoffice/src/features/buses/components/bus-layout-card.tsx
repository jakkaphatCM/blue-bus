"use client";

import { useTranslations } from "next-intl";
import { useState } from "react";
import { Button } from "@/components/button";
import type { BusDetail } from "../types";
import { BusLayoutDialog } from "./bus-layout-dialog";
import { SeatPreview } from "./seat-preview";

/**
 * "ผังที่นั่ง": the bus's seats. The layout may change until the bus has its
 * first trip ("แก้ผังที่นั่ง"); after that a 🔒 line says why it cannot.
 */
export function BusLayoutCard({ bus }: { bus: BusDetail }) {
  const t = useTranslations("buses.info");
  const [editing, setEditing] = useState(false);
  const { layoutVerdict } = bus;

  return (
    <section
      data-testid="bus-layout-card"
      aria-labelledby="bus-layout-title"
      className="flex flex-col gap-3 rounded-card border border-line bg-surface p-4 lg:p-5"
    >
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h2 id="bus-layout-title" className="text-base font-semibold">
          {t("layout")}
        </h2>
        <div className="flex items-center gap-3">
          <span data-testid="bus-layout-value" className="text-sm text-muted tabular-nums">
            {t("layoutValue", { layout: bus.layout, rows: bus.rowCount, seats: bus.capacity })}
          </span>
          {layoutVerdict.allowed ? (
            <Button
              intent="outline"
              size="sm"
              data-testid="bus-edit-layout"
              onClick={() => {
                setEditing(true);
              }}
            >
              {t("editLayout")}
            </Button>
          ) : null}
        </div>
      </div>
      <div className="flex justify-center">
        <SeatPreview seats={bus.seats} layout={bus.layout} />
      </div>
      {layoutVerdict.allowed ? (
        <p className="text-caption leading-normal text-muted">{t("layoutEditableHint")}</p>
      ) : (
        <p
          data-testid="bus-layout-locked"
          className="flex items-start gap-2 text-caption leading-normal text-muted"
        >
          <span aria-hidden="true">🔒</span>
          <span className="max-md:hidden">
            {t("layoutLocked", { count: layoutVerdict.tripCount })}
          </span>
          <span className="md:hidden">{t("layoutLockedShort")}</span>
        </p>
      )}
      {editing ? (
        <BusLayoutDialog
          bus={bus}
          onClose={() => {
            setEditing(false);
          }}
        />
      ) : null}
    </section>
  );
}
