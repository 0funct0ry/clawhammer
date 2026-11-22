import type { ToastKind, ToastOptions } from "./toastBus";

/**
 * One toast card: a title, an optional muted description, an optional outlined action button
 * and a close button, in a rounded white card. Props: `text` (title), `kind` (errors show the
 * title in red and announce as alerts), `description`, `action`, `onClose`. <Toast/> owns timing
 * and stacking.
 */
export function ToastItem({ text, kind, description, action, onClose }: { text: string; kind: ToastKind; onClose: () => void } & ToastOptions) {
  return (
    <div className={`toast-item ${kind}`} role={kind === "error" ? "alert" : "status"}>
      <div className="ti-body">
        <div className="ti-title">{text}</div>
        {description && <div className="ti-desc">{description}</div>}
      </div>
      {action && <button type="button" className="ti-action" onClick={() => { action.onClick(); onClose(); }}>{action.label}</button>}
      <button type="button" className="ti-close" aria-label="Dismiss notification" onClick={onClose}>
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" aria-hidden="true"><path d="M6 6l12 12M18 6 6 18" /></svg>
      </button>
    </div>
  );
}
