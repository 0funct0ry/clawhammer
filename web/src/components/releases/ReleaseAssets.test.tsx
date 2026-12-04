import { render, screen } from "@testing-library/react";
import { release } from "../../lib/releases.fixtures";
import { ReleaseAssets } from "./ReleaseAssets";

it("lists assets with size and downloads, then the two source archives", () => {
  render(<ReleaseAssets release={release} />);
  expect(screen.getByRole("link", { name: "app.tgz" })).toHaveAttribute("href", release.assets[0].url);
  expect(screen.getByText("2 KiB")).toBeInTheDocument();
  expect(screen.getByText("3 downloads")).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "Source code (zip)" })).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "Source code (tar.gz)" })).toBeInTheDocument();
});
