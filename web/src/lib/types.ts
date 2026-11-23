/** Shared UI types that used to live in the mock data module. */

/** Status icon variants (mockup `.st`). */
export type Status = "ok" | "err" | "run" | "warn" | "q" | "skip" | "open" | "pr" | "draft";

/** One pre-rendered diff row: hunk header, context, add or delete, with old/new line numbers. */
export type DiffRow = [kind: "h" | " " | "a" | "d", oldNo: number | "", newNo: number | "", text: string];

/** Trajectory event kinds (SPEC §2). */
export type TrajKind = "note" | "thought" | "tool_call" | "edit" | "command" | "test";

/** One Job log line with its style class. */
export type LogLine = [cls: "" | "step" | "dim" | "e" | "g" | "y", text: string];
