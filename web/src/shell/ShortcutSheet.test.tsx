import { render, screen } from "@testing-library/react";
import { ShortcutSheet } from "./ShortcutSheet";

it("lists the SPEC §19.4 keys", () => {
  render(<ShortcutSheet open onClose={() => {}} />);
  for (const k of ["⌘K", "g i", "j / k", "] / [", "n / p"]) expect(screen.getByText(k)).toBeInTheDocument();
});
