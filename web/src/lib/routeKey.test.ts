import { railKey } from "./routeKey";

it("maps global paths to rail entries", () => {
  expect(railKey("/")).toBe("home");
  expect(railKey("/issues")).toBe("issues");
  expect(railKey("/pulls")).toBe("pulls");
  expect(railKey("/acme/-/agents/scout")).toBe("agents");
  expect(railKey("/admin/users")).toBe("admin");
});

it("highlights nothing on owner, Repository and settings pages", () => {
  for (const p of ["/settings", "/acme", "/acme/-/settings", "/acme/demo", "/acme/demo/settings", "/acme/demo/pulls/4"]) expect(railKey(p)).toBe("");
});
