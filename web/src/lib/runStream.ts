import { LOG23, RUNS } from "../mock/data";
import { createStore } from "./store";
import { toast } from "../components/toastBus";

/** Simulated SSE tail of Run #318 job "test (go 1.23)": one line every 700 ms, then the Run fails on the 1.22 Job. */
export const runStore = createStore<{ lines: number; done: boolean }>({ lines: 0, done: false });
let timer: ReturnType<typeof setInterval> | undefined;

export function startRunStream(intervalMs = 700) {
  if (timer) return;
  timer = setInterval(() => {
    const s = runStore.get();
    if (s.done) return;
    if (s.lines < LOG23.length) runStore.set({ ...s, lines: s.lines + 1 });
    else {
      runStore.set({ ...s, done: true });
      RUNS[0].st = "err";
      toast("Run #318 finished: 1 Job failed");
      clearInterval(timer);
      timer = undefined;
    }
  }, intervalMs);
}
