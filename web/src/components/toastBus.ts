export type ToastKind = "success" | "error" | "info";
export interface ToastOptions {
  /** Muted second line under the title. */
  description?: string;
  /** Outlined button on the right, for example Undo. Clicking it runs `onClick` and closes the toast. */
  action?: { label: string; onClick: () => void };
}
export interface ToastMessage extends ToastOptions { text: string; kind: ToastKind }
type Listener = (msg: ToastMessage) => void;
const listeners = new Set<Listener>();

/** Show a toast from anywhere; the mounted <Toast/> renders it. `text` is the title; `kind` (default "success") tints errors; `opts` adds a description or an action button. */
export function toast(text: string, kind: ToastKind = "success", opts: ToastOptions = {}) { listeners.forEach((l) => l({ text, kind, ...opts })); }
export function subscribeToasts(l: Listener) { listeners.add(l); return () => { listeners.delete(l); }; }
