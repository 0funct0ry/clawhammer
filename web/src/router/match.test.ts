import { matchPath } from "./match";

describe("matchPath", () => {
  it("extracts params", () => {
    expect(matchPath("/:owner/:repo/issues/:n", "/acme/atlas-api/issues/4")).toEqual({ owner: "acme", repo: "atlas-api", n: "4" });
  });
  it("rejects length mismatch and static mismatch", () => {
    expect(matchPath("/:o/:r", "/a")).toBeNull();
    expect(matchPath("/admin/users", "/admin/orgs")).toBeNull();
  });
  it("supports wildcard tails", () => {
    expect(matchPath("/:o/:r/tree/*", "/a/b/tree/src/lib")).toEqual({ o: "a", r: "b", "*": "src/lib" });
  });
});
