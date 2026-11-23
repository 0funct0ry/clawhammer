import { render, screen } from "@testing-library/react";
import { compareDoc } from "./pulls.fixtures";
import { PullFiles } from "./PullFiles";

it("shows the file tree beside the diff", () => {
  render(<PullFiles url="/repos/bob/atlas-api/pulls/1" compare={compareDoc as never} />);
  expect(screen.getByRole("navigation", { name: "Changed files" })).toBeInTheDocument();
  expect(screen.getByRole("region", { name: "Changed files" })).toBeInTheDocument();
});
