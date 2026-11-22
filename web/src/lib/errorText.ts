import { ApiError } from "./api";

/** Human message for a failed API call (locked accounts mention the wait). */
export function errorText(e: unknown): string {
  if (e instanceof ApiError) return e.status === 429 && e.retryAfter ? `${e.message}` : e.message;
  return "Could not reach the server";
}
