import { fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { vi } from "vitest";
import { AssetDropZone, type QueuedFile } from "./AssetDropZone";

const f = (name: string) => new File(["x"], name);

it("collects chosen files and reports invalid names without queueing them", async () => {
  const onFiles = vi.fn();
  render(<AssetDropZone queue={[]} onFiles={onFiles} onCancel={() => {}} />);
  await userEvent.upload(screen.getByLabelText("Choose asset files"), [f("ok.tgz"), f("..")]);
  expect(onFiles).toHaveBeenCalledWith([expect.objectContaining({ name: "ok.tgz" })]);
  expect(screen.getByRole("alert")).toHaveTextContent("..");
});

it("accepts dropped files and shows progress, cancel and errors for the queue", async () => {
  const onFiles = vi.fn(), onCancel = vi.fn();
  const queue: QueuedFile[] = [{ id: 1, file: f("a.bin"), progress: 0.5, state: "uploading" }, { id: 2, file: f("b.bin"), progress: 0, state: "error", error: "too large" }];
  const { container } = render(<AssetDropZone queue={queue} onFiles={onFiles} onCancel={onCancel} />);
  fireEvent.drop(container.firstElementChild!.firstElementChild!, { dataTransfer: { files: [f("d.zip")] } });
  expect(onFiles).toHaveBeenCalled();
  expect(screen.getByRole("progressbar", { name: "Uploading a.bin" })).toHaveAttribute("aria-valuenow", "50");
  await userEvent.click(screen.getByRole("button", { name: "Cancel" }));
  expect(onCancel).toHaveBeenCalledWith(1);
  expect(screen.getByText("too large")).toBeInTheDocument();
});
