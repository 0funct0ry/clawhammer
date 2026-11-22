import { fireEvent, render, screen } from "@testing-library/react";
import { AuthCard } from "./AuthCard";

it("renders brand, title, subtitle, children and footer, and submits the form", () => {
  const onSubmit = vi.fn((e: React.FormEvent) => e.preventDefault());
  render(<AuthCard title="Sign in" subtitle="Welcome back" onSubmit={onSubmit} footer={<a href="/x">Other</a>}><button type="submit">Go</button></AuthCard>);
  expect(screen.getByRole("heading", { level: 1, name: "Sign in" })).toBeInTheDocument();
  expect(screen.getByText("Welcome back")).toBeInTheDocument();
  expect(screen.getByText("clawhammer")).toBeInTheDocument();
  expect(screen.getByText("Other")).toBeInTheDocument();
  fireEvent.click(screen.getByText("Go"));
  expect(onSubmit).toHaveBeenCalled();
});

it("omits subtitle and footer when not given", () => {
  const { container } = render(<AuthCard title="T" onSubmit={() => {}}><span /></AuthCard>);
  expect(container.querySelector(".sub")).toBeNull();
  expect(container.querySelector(".auth-foot")).toBeNull();
});
