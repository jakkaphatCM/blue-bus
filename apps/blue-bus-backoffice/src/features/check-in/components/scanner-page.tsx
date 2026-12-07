"use client";

import { useReducer, useState } from "react";
import { parseApiError } from "@/lib/api-error";
import { useCheckIn, useManifest, useVerify } from "../api/use-check-in";
import { useCamera } from "../hooks/use-camera";
import { useQrScan } from "../hooks/use-qr-scan";
import { checkInWindow } from "../utils/manifest";
import { retryTargets, scanReducer, scannerMode } from "../utils/scanner-state";
import { ScannerView } from "./scanner-view";

/** `/staff/trips/[tripId]/scan`: the camera scanner (C7) and its fallbacks (C8, closed states). */
export function ScannerPage({ tripId, viewerId }: { tripId: string; viewerId: string }) {
  const manifest = useManifest(tripId, { poll: true });
  const verify = useVerify(tripId);
  const checkIn = useCheckIn(tripId);
  const [state, dispatch] = useReducer(scanReducer, { step: "scanning" });

  const checkInState = manifest.data ? checkInWindow(manifest.data) : null;
  // useQrScan needs the video ref that useCamera owns, so its status is mirrored back here:
  // a detector that cannot load turns the camera off (no stream, no camera light).
  const [detectorDown, setDetectorDown] = useState(false);
  // Never asks for the camera while check-in is not open or scanning cannot run.
  const camera = useCamera(checkInState === "open" && !detectorDown);
  const cameraLive = camera.status === "live";

  const scan = useQrScan({
    videoRef: camera.videoRef,
    active: state.step === "scanning" && cameraLive,
    enabled: checkInState === "open",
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

  const down = scan.status === "unavailable";
  if (down !== detectorDown) setDetectorDown(down);

  const mode = scannerMode({
    manifestStatus: manifest.data
      ? "ok"
      : manifest.isPending
        ? "pending"
        : parseApiError(manifest.error).status === 404
          ? "error404"
          : "error",
    window: checkInState,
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
      preparing={scan.status === "loading"}
      tripId={tripId}
      onCheckIn={onCheckIn}
      onResume={() => {
        dispatch({ type: "resume" });
      }}
      onRetry={() => {
        const targets = retryTargets({
          camera: camera.status,
          detector: scan.status,
          manifestError: manifest.isError,
        });
        if (targets.camera) camera.retry();
        if (targets.detector) scan.retry();
        if (targets.manifest) void manifest.refetch();
      }}
    />
  );
}

/** The API error code, or null when the request never got an answer. */
function errorCode(error: unknown): string | null {
  const parsed = parseApiError(error);
  return parsed.status === 0 ? null : parsed.code;
}
