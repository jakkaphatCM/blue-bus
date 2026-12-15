"use client";

import { useTranslations } from "next-intl";
import { useId, useRef, useState } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { DIALOG_ACTIONS, ModalDialog } from "@/components/modal-dialog";
import { errorMessageKey } from "@/features/auth";
import { parseApiError, type ApiError } from "@/lib/api-error";
import type { BusImage } from "../types";
import { Spinner } from "./spinner";

export interface ConfirmImageDialogProps {
  image: BusImage;
  /** How many images the bus has, to say which ones move up. */
  count: number;
  /** The delete; rejects with the API error. */
  onConfirm: () => Promise<unknown>;
  /** "ยกเลิก", Esc, the backdrop, or the delete succeeded. */
  onClose: () => void;
}

/**
 * Confirms removing one image (a centred modal from lg, a bottom sheet below,
 * like ConfirmBusDialog). "ยกเลิก" is focused first; a refusal stays in the
 * dialog.
 */
export function ConfirmImageDialog({ image, count, onConfirm, onClose }: ConfirmImageDialogProps) {
  const t = useTranslations("buses.images.removeDialog");
  const tRoot = useTranslations();
  const titleId = useId();
  const bodyId = useId();
  const cancelRef = useRef<HTMLButtonElement>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  const n = image.position;
  // Gone already (404): deleting again cannot help.
  const gone = error?.status === 404;

  const shift =
    n === count
      ? null
      : n + 1 === count
        ? t("shiftOne", { from: count, to: n })
        : t("shiftMany", { from: n + 1, last: count });

  const confirm = async () => {
    if (busy) return;
    setBusy(true);
    setError(null);
    try {
      await onConfirm();
      onClose();
    } catch (raw) {
      setError(parseApiError(raw));
      setBusy(false);
    }
  };

  return (
    <ModalDialog
      busy={busy}
      onClose={onClose}
      initialFocusRef={cancelRef}
      labelledBy={titleId}
      describedBy={bodyId}
      testId="bus-image-remove-dialog"
    >
      <h2 id={titleId} className="text-xl font-bold">
        {t("title", { n })}
      </h2>
      {/* Decorative: the title names the image. */}
      <img
        src={image.url}
        alt=""
        className="aspect-[4/3] w-50 rounded-field border border-line bg-page object-cover"
      />
      <p id={bodyId} className="text-sm leading-relaxed">
        {shift ? `${t("body")} ${shift}` : t("body")}
      </p>
      {error ? (
        <Alert tone="error" data-testid="bus-image-remove-error">
          {tRoot(errorMessageKey(error.code))}
        </Alert>
      ) : null}
      <div className={DIALOG_ACTIONS}>
        <Button
          size="lg"
          intent="danger-solid"
          data-testid="bus-image-remove-confirm"
          disabled={busy || gone}
          aria-busy={busy}
          onClick={() => void confirm()}
        >
          {busy ? <Spinner /> : null}
          {t("confirm")}
        </Button>
        <Button
          ref={cancelRef}
          intent="outline"
          size="lg"
          data-testid="bus-image-remove-cancel"
          disabled={busy}
          onClick={onClose}
        >
          {t("cancel")}
        </Button>
      </div>
    </ModalDialog>
  );
}
