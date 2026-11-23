import "@testing-library/jest-dom/vitest";

// Node's experimental global localStorage can shadow jsdom's; provide a plain in-memory one.
const mem = new Map<string, string>();
Object.defineProperty(globalThis, "localStorage", {
  configurable: true,
  value: {
    getItem: (k: string) => mem.get(k) ?? null,
    setItem: (k: string, v: string) => void mem.set(k, String(v)),
    removeItem: (k: string) => void mem.delete(k),
    clear: () => mem.clear(),
  },
});
// Node-environment tests (e.g. the ESLint rule test) have no window.
if (typeof window !== "undefined") window.scrollTo = () => {};
