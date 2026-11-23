import type { ReactNode } from "react";
import { cn } from "../ui/cn";

const WIDTH = { wide: "max-w-[1280px]", default: "max-w-[1040px]", narrow: "max-w-[760px]" } as const;

/** Centres page content in a max-width column. `size`: wide 1280 px (dashboard, lists), default 1040 px, narrow 760 px (forms, explore). */
export function PageContainer({ size = "wide", className, children }: { size?: keyof typeof WIDTH; className?: string; children: ReactNode }) {
  return <div data-size={size} className={cn("mx-auto w-full px-4 pb-16 pt-5 sm:px-6", WIDTH[size], className)}>{children}</div>;
}
