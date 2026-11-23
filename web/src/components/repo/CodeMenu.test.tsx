import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../../router/Router";
import { mockFetch } from "../../test-utils/mockFetch";
import { CodeMenu } from "./CodeMenu";

it("offers ZIP and TAR.GZ downloads of the current ref next to the clone URL", async () => {
  mockFetch({ "GET /api/v1/meta": { body: { version: "x", commit: "y", features: {}, setup_complete: true } } });
  render(<Router><CodeMenu owner="a" repo="b" refName="release/1" clone={{ http: "http://h/a/b.git" }} /></Router>);
  await userEvent.click(screen.getByRole("button", { name: "Code" }));
  expect(screen.getByRole("link", { name: /Download ZIP/ })).toHaveAttribute("href", "/api/v1/repos/a/b/archive/release/1.zip");
  expect(screen.getByRole("link", { name: /Download TAR.GZ/ })).toHaveAttribute("href", "/api/v1/repos/a/b/archive/release/1.tar.gz");
  expect(screen.getByDisplayValue("http://h/a/b.git")).toBeInTheDocument();
});
