import { render, screen } from "@testing-library/react";
import { ArtifactsPanel } from "./ArtifactsPanel";

const a = { job_id: "j", job_key: "build", file_count: 3, sha256: "h", created_at: "2026-01-01T00:00:00Z" };

it("lists artifacts with download links and an Expired badge", () => {
  render(<ArtifactsPanel artifacts={[
    { ...a, id: "1", name: "dist", size: 2048, status: "available", expires_at: "2026-02-01T00:00:00Z" },
    { ...a, id: "2", name: "old", size: 0, status: "expired" },
  ]} />);
  expect(screen.getByRole("link", { name: "Download dist" })).toHaveAttribute("href", "/api/v1/artifacts/1/download");
  expect(screen.getByText("2 KiB")).toBeInTheDocument();
  expect(screen.getByText("Expired")).toBeInTheDocument();
  expect(screen.queryByRole("link", { name: "Download old" })).toBeNull();
});
it("explains the empty state", () => {
  render(<ArtifactsPanel artifacts={[]} />);
  expect(screen.getByText(/produced no Artifacts/)).toBeInTheDocument();
});
