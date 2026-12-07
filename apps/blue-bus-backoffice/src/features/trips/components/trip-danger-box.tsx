"use client";

import { useTranslations } from "next-intl";
import { Button } from "@/components/button";
import type { TripOpsView } from "../types";
import { PageBox } from "./trip-parts";

function DangerRow({
  text,
  action,
  testId,
  onClick,
}: {
  text: string;
  action: string;
  testId: string;
  onClick: () => void;
}) {
  return (
    <div className="flex items-center justify-between gap-3 border-b border-line py-2.5 last:border-b-0 max-md:flex-col max-md:items-stretch">
      <p className="text-sm text-faint">{text}</p>
      <Button
        intent="danger-outline"
        size="sm"
        data-testid={testId}
        className="flex-none"
        onClick={onClick}
      >
        {action}
      </Button>
    </div>
  );
}

/**
 * P1/P3/P6 danger box, for a scheduled trip only: "ลบเที่ยว" for a one-off trip
 * the server says may be deleted, then "ยกเลิกเที่ยว". Departed, completed and
 * cancelled trips get nothing. The buttons only open the confirm dialogs.
 */
export function TripDangerBox({
  trip,
  onCancel,
  onDelete,
}: {
  trip: Pick<TripOpsView, "status" | "cancellable" | "deleteBlock" | "overdue">;
  onCancel: () => void;
  onDelete: () => void;
}) {
  const t = useTranslations("trips.page.danger");
  if (trip.status !== "scheduled") return null;
  const canDelete = trip.deleteBlock === null;
  const canCancel = trip.cancellable;
  if (!canDelete && !canCancel) return null;
  const cancelText = canDelete
    ? t("cancelInstead")
    : trip.overdue
      ? t("cancelOverdue")
      : t("cancelBody");
  return (
    <PageBox testId="trip-danger-box" className="border-danger-border">
      <h2 className="mb-1 text-lead font-semibold text-danger">{t("title")}</h2>
      {canDelete ? (
        <DangerRow
          text={t("deleteBody")}
          action={t("delete")}
          testId="trip-delete-open"
          onClick={onDelete}
        />
      ) : null}
      {canCancel ? (
        <DangerRow
          text={cancelText}
          action={t("cancel")}
          testId="trip-cancel-open"
          onClick={onCancel}
        />
      ) : null}
    </PageBox>
  );
}
