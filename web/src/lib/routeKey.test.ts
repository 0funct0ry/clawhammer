import { railKey } from "./routeKey";

it("maps paths to rail entries", () => {
  expect(railKey("/")).toBe("home");
  expect(railKey("/northwind/atlas-api")).toBe("repo");
  expect(railKey("/northwind/atlas-api/blob/x.go")).toBe("repo");
  expect(railKey("/northwind/atlas-api/pulls/57/files")).toBe("pulls");
  expect(railKey("/northwind/atlas-api/runs/318")).toBe("runs");
  expect(railKey("/northwind/-/agents/scout")).toBe("agents");
  expect(railKey("/northwind/atlas-api/leases")).toBe("leases");
  expect(railKey("/admin/runners")).toBe("admin");
});
