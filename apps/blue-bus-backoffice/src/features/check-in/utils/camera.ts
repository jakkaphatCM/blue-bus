export type CameraFailure = "denied" | "unavailable";

export const CAMERA_CONSTRAINTS: MediaStreamConstraints = {
  video: { facingMode: { ideal: "environment" } },
  audio: false,
};

export function classifyCameraError(err: unknown): CameraFailure {
  const name = err instanceof Error ? err.name : undefined;
  return name === "NotAllowedError" || name === "SecurityError" ? "denied" : "unavailable";
}

export function stopStream(stream: MediaStream | null): void {
  if (!stream) return;
  for (const track of stream.getTracks()) track.stop();
}

export function openCamera(media: Pick<MediaDevices, "getUserMedia"> | undefined): {
  result: Promise<MediaStream>;
  cancel: () => void;
} {
  if (!media) {
    return {
      result: Promise.reject(new TypeError("mediaDevices is not available")),
      cancel: () => undefined,
    };
  }
  let cancelled = false;
  const result = media.getUserMedia(CAMERA_CONSTRAINTS).then((stream) => {
    if (cancelled) {
      stopStream(stream);
      throw new DOMException("camera request cancelled", "AbortError");
    }
    return stream;
  });
  return {
    result,
    cancel: () => {
      cancelled = true;
    },
  };
}

/** Calls `onEnded` once when any video track ends on its own (the OS took the camera). Returns an unsubscribe. */
export function watchTrackEnd(stream: MediaStream, onEnded: () => void): () => void {
  const tracks = stream.getVideoTracks();
  let fired = false;
  const handler = () => {
    if (fired) return;
    fired = true;
    onEnded();
  };
  for (const track of tracks) track.addEventListener("ended", handler);
  return () => {
    for (const track of tracks) track.removeEventListener("ended", handler);
  };
}
