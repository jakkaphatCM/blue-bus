"use client";

import { useLocale, useTranslations } from "next-intl";
import { useId, useRef, useState } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { DIALOG_ACTIONS, ModalDialog } from "@/components/modal-dialog";
import { RouteLabel } from "@/components/route-arrow";
import { errorMessageKey } from "@/features/auth";
import { parseApiError, type ApiError } from "@/lib/api-error";
import { blockReasonKey } from "@/lib/catalogue-block";
import type { Locale } from "@/lib/format-date";
import { stationLabel } from "@/lib/station-label";
import type { RouteDetail } from "../types";
import { routeRefusal } from "../utils/route-status";
import { Spinner } from "./spinner";

export type RouteAction = "deactivate" | "activate" | "delete";

export interface ConfirmRouteDialogProps {
  action: RouteAction;
  route: RouteDetail;
  /** The write; rejects with the API error. */
  onConfirm: () => Promise<unknown>;
  /** "ยกเลิก", Esc, the backdrop, or the write succeeded. */
  onClose: () => void;
}

/** The refusal in words: a catalogue block names its reason, an inactive station names its end. */
function useRefusalText(error: ApiError | null, route: RouteDetail, locale: Locale): string | null {
  const t = useTranslations("routes.errors");
  const tRoot = useTranslations();
  if (!error) return null;
  const refusal = routeRefusal(error, route);
  switch (refusal.kind) {
    case "block":
      return tRoot(blockReasonKey(refusal.reason), { count: refusal.count });
    case "stationInactive":
      return t(`${refusal.end}Inactive`, { station: stationLabel(refusal.station, locale) });
    case "code": {
      const message = tRoot(errorMessageKey(refusal.code));
      return refusal.refreshed ? t("withRefresh", { message }) : message;
    }
  }
}

/**
 * Confirms a deactivate, activate or delete. "ยกเลิก" is focused first. A
 * refusal stays in the dialog with the server's reason; the hooks have
 * refetched the route by then, so the card behind shows the new state too.
 */
export function ConfirmRouteDialog({ action, route, onConfirm, onClose }: ConfirmRouteDialogProps) {
  const t = useTranslations(`routes.dialog.${action}`);
  const locale = useLocale() as Locale;
  const titleId = useId();
  const bodyId = useId();
  const cancelRef = useRef<HTMLButtonElement>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  const errorText = useRefusalText(error, route, locale);
  // Refused (409) or gone (404): sending it again cannot help. A network error may retry.
  const refused = error !== null && (error.status === 404 || error.status === 409);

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
      testId={`route-${action}-dialog`}
    >
      <h2 id={titleId} className="text-xl font-bold">
        {t.rich("title", {
          name: () => (
            <RouteLabel origin={route.origin} destination={route.destination} locale={locale} />
          ),
        })}
      </h2>
      <p id={bodyId} className="text-sm leading-relaxed">
        {t("body")}
      </p>
      {errorText ? (
        <Alert tone="error" data-testid={`route-${action}-error`}>
          {errorText}
        </Alert>
      ) : null}
      <div className={DIALOG_ACTIONS}>
        <Button
          size="lg"
          intent={action === "activate" ? "primary" : "danger-solid"}
          data-testid={`route-${action}-confirm`}
          disabled={busy || refused}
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
          data-testid={`route-${action}-cancel`}
          disabled={busy}
          onClick={onClose}
        >
          {t("cancel")}
        </Button>
      </div>
    </ModalDialog>
  );
}
