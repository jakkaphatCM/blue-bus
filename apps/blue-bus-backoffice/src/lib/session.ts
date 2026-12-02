// Server-only: pulls auth() into the module graph. Never import this from a
// client component.
import { cache } from "react";
import { auth } from "@/auth";

/**
 * The Auth.js session, read once per server request. The area layout, its
 * ability check and its page all call this, so the jwt callback (and a
 * possible token refresh) runs once instead of once per caller.
 */
export const currentSession = cache(() => auth());
