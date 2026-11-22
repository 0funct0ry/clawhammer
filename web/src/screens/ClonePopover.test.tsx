import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { ClonePopover } from "./ClonePopover";

it("switches between HTTP and SSH and shows the host key fingerprint", async () => {
  mockFetch({ "GET /api/v1/meta": { body: { ssh: { host: "h:2222", host_key_fingerprint: "SHA256:hostfp", host_key_type: "ssh-ed25519" } } } });
  render(<ClonePopover clone={{ http: "http://h/d/a.git", ssh: "ssh://git@h:2222/d/a.git" }} />);
  expect(screen.getByLabelText("HTTP clone URL")).toHaveValue("http://h/d/a.git");
  await userEvent.click(screen.getByRole("tab", { name: "SSH" }));
  expect(screen.getByLabelText("SSH clone URL")).toHaveValue("ssh://git@h:2222/d/a.git");
  expect(await screen.findByTestId("host-fp")).toHaveTextContent("SHA256:hostfp");
});

it("has no SSH tab when the server has SSH disabled", () => {
  mockFetch({ "GET /api/v1/meta": { body: {} } });
  render(<ClonePopover clone={{ http: "http://h/d/a.git" }} />);
  expect(screen.queryByRole("tab", { name: "SSH" })).toBeNull();
});
