import { render, screen } from "@testing-library/react";
import { EmptyRepo } from "./EmptyRepo";

it("shows the clone URL and push commands for the branch", () => {
  render(<EmptyRepo url="http://h/daniel/atlas-api.git" branch="main" />);
  expect(screen.getByLabelText("HTTP clone URL")).toHaveValue("http://h/daniel/atlas-api.git");
  expect(screen.getByLabelText("Existing push commands")).toHaveValue("git remote add origin http://h/daniel/atlas-api.git && git push -u origin main");
  expect(screen.getByText(/Personal Access Token/)).toBeInTheDocument();
});
