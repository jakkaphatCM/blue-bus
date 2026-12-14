"use client";

import { useTranslations } from "next-intl";
import { useId, useMemo, useRef, useState } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { Dropdown } from "@/components/dropdown";
import { DIALOG_ACTIONS, ModalDialog } from "@/components/modal-dialog";
import { errorMessageKey } from "@/features/auth";
import { parseApiError, type ApiError } from "@/lib/api-error";
import { catalogueBlockReason } from "@/lib/catalogue-block";
import { useUpdateBus } from "../api/use-buses";
import type { BusDetail, BusLayout } from "../types";
import { busBlockReasonKey } from "../utils/bus-status";
import { MAX_ROWS, MIN_ROWS, seatLayout } from "../utils/seat-layout";
import { LayoutOptions, LayoutPreview } from "./layout-fields";
import { Spinner } from "./spinner";

export interface BusLayoutDialogProps {
  bus: BusDetail;
  /** The first draft; defaults to the bus's own layout and rows. */
  initial?: { layout: BusLayout; rowCount: number };
  /** "ยกเลิก", Esc, the backdrop, or the save succeeded. */
  onClose: () => void;
}

const LAYOUT_LOCKED = "BUS_LAYOUT_LOCKED";

/**
 * "แก้ผังที่นั่ง": a new layout and row count with a live preview and the seat
 * change. Sends `{layout, rowCount}` only; the bus's own layout is not a
 * change, so it cannot be saved. A refusal (the bus got a trip meanwhile)
 * stays here in bus wording; the hook has refetched the bus, so the card
 * behind shows its lock line.
 */
export function BusLayoutDialog({ bus, initial, onClose }: BusLayoutDialogProps) {
  const t = useTranslations("buses.layoutDialog");
  const tForm = useTranslations("buses.form");
  const tRoot = useTranslations();
  const titleId = useId();
  const bodyId = useId();
  const layoutName = useId();
  const cancelRef = useRef<HTMLButtonElement>(null);
  const update = useUpdateBus(bus.id);
  const [layout, setLayout] = useState<BusLayout>(initial?.layout ?? bus.layout);
  const [rowCount, setRowCount] = useState<number>(initial?.rowCount ?? bus.rowCount);
  const [error, setError] = useState<ApiError | null>(null);
  const busy = update.isPending;
  const unchanged = layout === bus.layout && rowCount === bus.rowCount;
  const seatCount = seatLayout(layout, rowCount).length;
  const locked = error?.code === LAYOUT_LOCKED;
  const rowOptions = useMemo(
    () =>
      Array.from({ length: MAX_ROWS - MIN_ROWS + 1 }, (_, i) => {
        const count = MIN_ROWS + i;
        return { value: String(count), label: tForm("rowCountValue", { count }) };
      }),
    [tForm],
  );

  const errorText = (() => {
    if (!error) return null;
    if (locked) {
      // Counted on the refetched bus: the trip that locked it is in there by now.
      // If that refetch failed the count is still 0, so the sentence drops it.
      const reason = catalogueBlockReason(error) ?? "has_trips";
      const count = bus.layoutVerdict.tripCount;
      return tRoot(busBlockReasonKey(reason, count), { count });
    }
    return tRoot(errorMessageKey(error.code));
  })();

  const save = async () => {
    if (busy || unchanged || locked) return;
    setError(null);
    try {
      await update.mutateAsync({ layout, rowCount });
      onClose();
    } catch (raw) {
      setError(parseApiError(raw));
    }
  };

  return (
    <ModalDialog
      busy={busy}
      onClose={onClose}
      initialFocusRef={cancelRef}
      labelledBy={titleId}
      describedBy={bodyId}
      testId="bus-layout-dialog"
      className="lg:w-160"
    >
      <h2 id={titleId} className="text-xl font-bold">
        {t("title")}
      </h2>
      <div className="flex flex-col gap-3.5 lg:flex-row lg:gap-6">
        <div className="flex min-w-0 flex-1 flex-col gap-3.5">
          <fieldset disabled={busy} className="flex min-w-0 flex-col gap-1.5">
            <legend className="float-left mb-1.5 w-full text-sm font-medium">
              {tForm("layout")}
            </legend>
            <LayoutOptions
              name={layoutName}
              value={layout}
              onChange={setLayout}
              testIdPrefix="bus-layout"
            />
          </fieldset>
          <div className="flex flex-col gap-1.5">
            <label htmlFor="bus-layout-row-count" className="text-sm font-medium">
              {tForm("rowCount")}
            </label>
            <Dropdown
              id="bus-layout-row-count"
              data-testid="bus-layout-row-count"
              value={String(rowCount)}
              options={rowOptions}
              disabled={busy}
              onChange={(value) => {
                setRowCount(Number(value));
              }}
              className="h-11"
            />
          </div>
          <div id={bodyId} aria-live="polite">
            {unchanged ? null : (
              <Alert tone="info" data-testid="bus-layout-change">
                {t("seatChange", { from: bus.capacity, to: seatCount })}
              </Alert>
            )}
          </div>
        </div>
        <LayoutPreview
          layout={layout}
          rowCount={rowCount}
          title={t("previewTitle")}
          testIdPrefix="bus-layout"
        />
      </div>
      {errorText ? (
        <Alert tone="error" data-testid="bus-layout-error">
          {errorText}
        </Alert>
      ) : null}
      <div className={DIALOG_ACTIONS}>
        <Button
          size="lg"
          data-testid="bus-layout-submit"
          disabled={busy || unchanged || locked}
          aria-busy={busy}
          onClick={() => void save()}
        >
          {busy ? <Spinner /> : null}
          {t("save")}
        </Button>
        <Button
          ref={cancelRef}
          intent="outline"
          size="lg"
          data-testid="bus-layout-cancel"
          disabled={busy}
          onClick={onClose}
        >
          {t("cancel")}
        </Button>
      </div>
    </ModalDialog>
  );
}
