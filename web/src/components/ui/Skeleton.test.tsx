import { render } from "@testing-library/react";
import { Skeleton } from "./Skeleton";

it("is aria-hidden and honours className", () => {
  const { container } = render(<Skeleton className="h-4 w-20" />);
  const el = container.firstElementChild!;
  expect(el).toHaveAttribute("aria-hidden", "true");
  expect(el).toHaveClass("h-4");
});
