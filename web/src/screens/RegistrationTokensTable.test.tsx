import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { vi } from "vitest";
import { RegistrationTokensTable } from "./RegistrationTokensTable";

const t = (id: string, status: "active" | "used" | "expired") => ({ id, scope: "repo", status, created_at: "2026-01-01T00:00:00Z", expires_at: "2026-01-02T00:00:00Z" });

it("offers Revoke only for active tokens", async () => {
  const revoke = vi.fn();
  render(<RegistrationTokensTable tokens={[t("1", "active"), t("2", "used"), t("3", "expired")]} onRevoke={revoke} />);
  expect(screen.getAllByRole("button", { name: "Revoke token" })).toHaveLength(1);
  await userEvent.click(screen.getByRole("button", { name: "Revoke token" }));
  expect(revoke).toHaveBeenCalledWith(expect.objectContaining({ id: "1" }));
});
it("renders nothing without tokens", () => {
  const { container } = render(<RegistrationTokensTable tokens={[]} onRevoke={() => {}} />);
  expect(container).toBeEmptyDOMElement();
});
