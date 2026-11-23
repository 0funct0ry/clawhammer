import { repoOf } from "./repoOf";

it("finds the Repository and ignores global pages", () => {
  expect(repoOf("/acme/demo/issues")).toEqual({ owner: "acme", repo: "demo" });
  for (const p of ["/", "/acme", "/explore/repos", "/new/repo", "/milestones", "/acme/-/settings"]) expect(repoOf(p)).toBeNull();
});
