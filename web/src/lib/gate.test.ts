import { gateRedirect } from "./gate";

it.each([
  ["setup", "/", "/setup"], ["setup", "/setup", null], ["setup", "/sign-in", "/setup"],
  ["anon", "/", "/sign-in"], ["anon", "/sign-in", null], ["anon", "/register", null], ["anon", "/setup", "/sign-in"],
  ["authed", "/", null], ["authed", "/sign-in", "/"], ["authed", "/setup", "/"], ["authed", "/register", "/"], ["authed", "/acme", null],
  ["loading", "/", null],
] as const)("%s at %s -> %s", (status, path, want) => {
  expect(gateRedirect(status, path)).toBe(want);
});
