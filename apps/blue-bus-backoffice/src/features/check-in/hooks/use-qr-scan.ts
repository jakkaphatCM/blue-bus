"use client";

import { useCallback, useEffect, useRef, useState, type RefObject } from "react";

import { createQrDetector, type QrDetector } from "../utils/qr-detector";
import { createScanLoop } from "../utils/scan-loop";

export type QrScanStatus = "loading" | "ready" | "unavailable";

export function useQrScan({
  videoRef,
  active,
  onCode,
}: {
  videoRef: RefObject<HTMLVideoElement | null>;
  active: boolean;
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
    let cancelled = false;
    createQrDetector().then(
      (detector) => {
        if (!cancelled) setLoaded({ attempt, detector });
      },
      () => {
        if (!cancelled) setLoaded({ attempt, detector: null });
      },
    );
    return () => {
      cancelled = true;
    };
  }, [attempt]);

  const current = loaded?.attempt === attempt ? loaded : null;
  const detector = current?.detector ?? null;
  const status: QrScanStatus = !current ? "loading" : detector ? "ready" : "unavailable";

  useEffect(() => {
    if (!active || !detector) return;
    const loop = createScanLoop({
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
    loop.start();
    return () => {
      loop.stop();
    };
  }, [active, detector, videoRef]);

  const retry = useCallback(() => {
    setAttempt((n) => n + 1);
  }, []);
  return { status, retry };
}
