"use client";

import { useCallback, useEffect, useRef, useState, type RefObject } from "react";

import { createQrDetector, type QrDetector } from "../utils/qr-detector";
import { createScanDriver } from "../utils/scan-loop";

export type QrScanStatus = "loading" | "ready" | "unavailable";

export function useQrScan({
  videoRef,
  active,
  enabled,
  onCode,
}: {
  videoRef: RefObject<HTMLVideoElement | null>;
  active: boolean;
  /** The detector (and on iOS the wasm) is created only while enabled. */
  enabled: boolean;
  onCode: (value: string) => void;
}): { status: QrScanStatus; retry: () => void } {
  const [attempt, setAttempt] = useState(0);
  const [loaded, setLoaded] = useState<{
    attempt: number;
    detector: QrDetector | null;
  } | null>(null);
  const onCodeRef = useRef(onCode);
  useEffect(() => {
    onCodeRef.current = onCode;
  });

  useEffect(() => {
    if (!enabled) return;
    let cancelled = false;
    createQrDetector().then(
      (detector) => {
        if (!cancelled) setLoaded({ attempt, detector });
      },
      (err: unknown) => {
        console.warn("QR detector failed to load", err);
        if (!cancelled) setLoaded({ attempt, detector: null });
      },
    );
    return () => {
      cancelled = true;
    };
  }, [attempt, enabled]);

  const current = loaded?.attempt === attempt ? loaded : null;
  const detector = enabled ? (current?.detector ?? null) : null;
  const status: QrScanStatus =
    !enabled || !current ? "loading" : detector ? "ready" : "unavailable";

  const driverRef = useRef<ReturnType<typeof createScanDriver> | null>(null);
  useEffect(() => {
    if (!detector) return;
    const driver = createScanDriver({
      detect: async () => {
        const video = videoRef.current;
        if (!video || video.readyState < 2) return null;
        return detector.detect(video);
      },
      onCode: (value) => {
        onCodeRef.current(value);
      },
      now: () => Date.now(),
      setTimer: (fn, ms) => setTimeout(fn, ms),
      clearTimer: (id) => {
        clearTimeout(id as ReturnType<typeof setTimeout>);
      },
    });
    driverRef.current = driver;
    return () => {
      driver.dispose();
      driverRef.current = null;
    };
  }, [detector, videoRef]);

  useEffect(() => {
    driverRef.current?.setActive(active);
  }, [active, detector]);

  const retry = useCallback(() => {
    setAttempt((n) => n + 1);
  }, []);
  return { status, retry };
}
