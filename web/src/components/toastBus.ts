type Listener = (msg: string) => void;
const listeners = new Set<Listener>();

/** Show a toast from anywhere; a mounted <ToastHost/> renders it. */
export function toast(msg: string) { listeners.forEach((l) => l(msg)); }
export function subscribeToasts(l: Listener) { listeners.add(l); return () => { listeners.delete(l); }; }
