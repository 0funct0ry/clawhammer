import { render, screen } from "@testing-library/react";
import { PageContainer } from "./PageContainer";

it("applies the width for each size", () => {
  const { rerender } = render(<PageContainer>x</PageContainer>);
  expect(screen.getByText("x")).toHaveClass("max-w-[1280px]");
  rerender(<PageContainer size="narrow">x</PageContainer>);
  expect(screen.getByText("x")).toHaveClass("max-w-[760px]");
  rerender(<PageContainer size="default">x</PageContainer>);
  expect(screen.getByText("x")).toHaveClass("max-w-[1040px]");
});
