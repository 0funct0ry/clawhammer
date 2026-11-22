import { render, screen } from "@testing-library/react";
import { TokenSecretDialog } from "./TokenSecretDialog";

it("shows the secret once and stays closed without one", () => {
  const { rerender } = render(<TokenSecretDialog secret={null} onClose={() => {}} />);
  expect(screen.queryByRole("dialog")).toBeNull();
  rerender(<TokenSecretDialog secret="cwh_pat_abc" onClose={() => {}} />);
  expect(screen.getByLabelText("Token")).toHaveValue("cwh_pat_abc");
  expect(screen.getByText(/only time the token is shown/)).toBeInTheDocument();
});
