/** Sticky "New activity — show" pill shown over a timeline when live updates arrived while the reader was composing or scrolled; clicking it loads them. Renders nothing when `show` is false. */
export function NewActivityPill({ show, onClick }: { show: boolean; onClick: () => void }) {
  if (!show) return null;
  return (
    <button type="button" onClick={onClick} className="fixed bottom-14 left-1/2 z-40 -translate-x-1/2 cursor-pointer rounded-full border border-border bg-primary px-4 py-1.5 text-xs font-semibold text-primary-foreground shadow-lg">
      New activity — show
    </button>
  );
}
