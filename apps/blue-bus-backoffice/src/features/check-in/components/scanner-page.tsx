"use client";

import { useReducer } from "react";
import { parseApiError } from "@/lib/api-error";
import { useCheckIn, useManifest, useVerify } from "../api/use-check-in";
import { useCamera } from "../hooks/use-camera";
import { useQrScan } from "../hooks/use-qr-scan";
import { checkInWindow } from "../utils/manifest";
import { scanReducer, scannerMode } from "../utils/scanner-state";
import { ScannerView } from "./scanner-view";

/** `/staff/trips/[tripId]/scan`: the camera scanner (C7) and its fallbacks (C8, closed states). */
export function ScannerPage({ tripId, viewerId }: { tripId: string; viewerId: string }) {
  const manifest = useManifest(tripId, { poll: true });
  const verify = useVerify(tripId);
  const checkIn = useCheckIn(tripId);
  const [state, dispatch] = useReducer(scanReducer, { step: "scanning" });

  const window = manifest.data ? checkInWindow(manifest.data) : null;
  // Never asks for the camera while check-in is not open, and does not depend on scannerMode.
  const camera = useCamera(window === "open");
  const cameraLive = camera.status === "live";

  const scan = useQrScan({
    videoRef: camera.videoRef,
    active: state.step === "scanning" && cameraLive,
    onCode: (value) => {
      dispatch({ type: "code" });
      verify.mutate(value.trim(), {
        onSuccess: (verdict) => {
          dispatch({ type: "verified", verdict });
        },
        onError: (error) => {
          dispatch({ type: "verifyFailed", code: errorCode(error) });
        },
      });
    },
  });

  const mode = scannerMode({
    manifestStatus: manifest.data
      ? "ok"
      : manifest.isPending
        ? "pending"
        : parseApiError(manifest.error).status === 404
          ? "error404"
          : "error",
    window,
    camera: camera.status,
    detector: scan.status,
  });

  const onCheckIn = () => {
    if (state.step !== "verdict" || state.verdict.outcome !== "valid") return;
    dispatch({ type: "checkIn" });
    checkIn.mutate(
      { ticketIds: [state.verdict.ticketId], method: "qr" },
      {
        onSuccess: (results) => {
          dispatch({ type: "checkedIn", results });
        },
        onError: (error) => {
          dispatch({ type: "checkInFailed", code: errorCode(error) });
        },
      },
    );
  };

  return (
    <ScannerView
      mode={mode}
      manifest={manifest.data ?? null}
      state={state}
      viewerId={viewerId}
      videoRef={camera.videoRef}
      tripId={tripId}
      onCheckIn={onCheckIn}
      onResume={() => {
        dispatch({ type: "resume" });
      }}
      onRetry={() => {
        camera.retry();
        scan.retry();
        if (manifest.isError) void manifest.refetch();
      }}
    />
  );
}

/** The API error code, or null when the request never got an answer. */
function errorCode(error: unknown): string | null {
  const parsed = parseApiError(error);
  return parsed.status === 0 ? null : parsed.code;
}
