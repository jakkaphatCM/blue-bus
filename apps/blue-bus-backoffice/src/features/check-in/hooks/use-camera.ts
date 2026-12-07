"use client";

import { useCallback, useEffect, useRef, useState, type RefObject } from "react";

import {
  classifyCameraError,
  openCamera,
  stopStream,
  watchTrackEnd,
  type CameraFailure,
} from "../utils/camera";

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
  const streamRef = useRef<MediaStream | null>(null);
  const key = `${String(enabled)}:${String(attempt)}`;

  useEffect(() => {
    if (!enabled) return;
    const { result, cancel } = openCamera(
      typeof navigator === "undefined" ? undefined : navigator.mediaDevices,
    );
    let stream: MediaStream | null = null;
    let active = true;
    let unwatch: (() => void) | null = null;
    result.then(
      (s) => {
        if (!active) {
          stopStream(s);
          return;
        }
        stream = s;
        streamRef.current = s;
        unwatch = watchTrackEnd(s, () => {
          setState({ key, status: "unavailable" });
        });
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
      unwatch?.();
      stopStream(stream);
      streamRef.current = null;
      const video = videoRef.current;
      if (video) video.srcObject = null;
    };
  }, [enabled, attempt, key]);

  // Runs after every render so a <video> that mounts after the stream arrived still gets it.
  useEffect(() => {
    const video = videoRef.current;
    const s = streamRef.current;
    if (!video || !s || video.srcObject === s) return;
    video.muted = true;
    video.playsInline = true;
    video.srcObject = s;
    void video.play().catch(() => undefined);
  });

  const retry = useCallback(() => {
    setAttempt((n) => n + 1);
  }, []);

  const status: CameraStatus = !enabled ? "idle" : state.key === key ? state.status : "starting";
  return { videoRef, status, retry };
}
