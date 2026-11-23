import { render, screen } from "@testing-library/react";
import { LanguagesBar } from "./LanguagesBar";

it("shows percentages in the legend and a text alternative", () => {
  render(<LanguagesBar languages={[{ name: "Go", bytes: 750 }, { name: "Shell", bytes: 250 }]} />);
  expect(screen.getByText("75.0%")).toBeInTheDocument();
  expect(screen.getByRole("img")).toHaveAccessibleName("Languages: Go 75.0%, Shell 25.0%");
});

it("groups the tail as Other and renders nothing when empty", () => {
  const many = Array.from({ length: 12 }, (_, i) => ({ name: `L${i}`, bytes: 10 }));
  const { container, rerender } = render(<LanguagesBar languages={many} />);
  expect(screen.getByText("Other")).toBeInTheDocument();
  rerender(<LanguagesBar languages={[]} />);
  expect(container).toBeEmptyDOMElement();
});
