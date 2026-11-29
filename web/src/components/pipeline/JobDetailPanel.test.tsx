import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { JobDetailPanel } from "./JobDetailPanel";

const node = { key: "test", name: "test", image: "golang:1.23", needs: ["lint"], matrix_size: 2, steps: 3, depth: 1, when: "x", services: ["postgres"], env_keys: ["DATABASE_URL"] };

it("lists the Job's facts and closes", async () => {
  const close = vi.fn();
  render(<JobDetailPanel node={node} onClose={close} />);
  for (const t of ["golang:1.23", "lint", "postgres", "DATABASE_URL", "2 instances"]) expect(screen.getByText(t)).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Close" }));
  expect(close).toHaveBeenCalled();
});

it("shows planned instances with reasons", () => {
  render(<JobDetailPanel node={node} onClose={() => {}} instances={[{ id: "test[go=1.22]", key: "test", name: "t", check: "c", image: "i", state: "skipped", reason: "needs lint, which is skipped", timeout: "1h", steps: 3 }]} />);
  expect(screen.getByText("test[go=1.22]")).toBeInTheDocument();
  expect(screen.getByText("needs lint, which is skipped")).toBeInTheDocument();
});
