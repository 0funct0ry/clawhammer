// Minimal typings for the few Node APIs the e2e specs use (the project has no @types/node).
declare module "node:child_process" {
  export function execFileSync(file: string, args: string[], opts?: { cwd?: string; env?: Record<string, string | undefined> }): unknown;
}
declare module "node:fs" {
  export function mkdtempSync(prefix: string): string;
  export function mkdirSync(path: string, opts?: { recursive?: boolean }): void;
  export function writeFileSync(path: string, data: string): void;
  export function readFileSync(path: string | URL, enc: "utf8"): string;
}
declare module "node:os" { export function tmpdir(): string }
declare module "node:path" { export function join(...p: string[]): string }
declare const process: { env: Record<string, string | undefined>; argv: string[]; exit(code: number): never };
declare module "node:crypto" {
  export function createHmac(alg: string, key: string): { update(data: string): { digest(enc: "hex"): string } };
}
