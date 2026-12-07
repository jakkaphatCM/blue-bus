"use client";

import { useCallback, useEffect, useRef, useState, type RefObject } from "react";

import { classifyCameraError, openCamera, stopStream, type CameraFailure } from "../utils/camera";

export type CameraStatus = "idle" | "starting" | "live" | CameraFailure;

export function useCamera(enabled: boolean): {
  videoRef: RefObject<HTMLVideoElement | null>;
  status: CameraStatus;
  retry: () => void;
} {
  const videoRef = useRef<HTMLVideoElement | null>(null);
  const [attempt, setAttempt] = useState(0);
  const [state, setState] = useState<{ key: string; status: CameraStatus }>({
    key: "",
    status: "idle",
  });
  const key = `${String(enabled)}:${String(attempt)}`;

  useEffect(() => {
    if (!enabled) return;
    const { result, cancel } = openCamera(
      typeof navigator === "undefined" ? undefined : navigator.mediaDevices,
    );
    let stream: MediaStream | null = null;
    let active = true;
    result.then(
      (s) => {
        if (!active) {
          stopStream(s);
          return;
        }
        stream = s;
        const video = videoRef.current;
        if (video) {
          video.muted = true;
          video.playsInline = true;
          video.srcObject = s;
          void video.play().catch(() => undefined);
        }
        setState({ key, status: "live" });
      },
      (err: unknown) => {
        if (!active) return;
        setState({ key, status: classifyCameraError(err) });
      },
    );
    return () => {
      active = false;
      cancel();
      stopStream(stream);
      const video = videoRef.current;
      if (video) video.srcObject = null;
    };
  }, [enabled, attempt, key]);

  const retry = useCallback(() => {
    setAttempt((n) => n + 1);
  }, []);

  const status: CameraStatus = !enabled ? "idle" : state.key === key ? state.status : "starting";
  return { videoRef, status, retry };
}
