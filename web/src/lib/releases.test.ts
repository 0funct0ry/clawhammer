import { assetNameError, releaseState, tagApi, tagWeb } from "./releases";

it("names the state of a Release", () => {
  expect(releaseState({ draft: true, prerelease: false, latest: false })).toBe("draft");
  expect(releaseState({ draft: false, prerelease: true, latest: false })).toBe("pre-release");
  expect(releaseState({ draft: false, prerelease: false, latest: true })).toBe("latest");
  expect(releaseState({ draft: false, prerelease: false, latest: false })).toBe("published");
});

it("escapes tags with slashes for the API but keeps them in web paths", () => {
  expect(tagApi("rel/1.0")).toBe("rel%2F1.0");
  expect(tagWeb("rel/1.0")).toBe("rel/1.0");
});

it("rejects asset names with slashes or nothing", () => {
  expect(assetNameError("a.tgz")).toBe("");
  expect(assetNameError("")).not.toBe("");
  expect(assetNameError("a/b")).not.toBe("");
  expect(assetNameError("..")).not.toBe("");
});
