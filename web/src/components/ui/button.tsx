// Buttons, in the few looks the design allows.
import { cva, type VariantProps } from "class-variance-authority";
import { Slot } from "radix-ui";
import type { ComponentProps } from "react";
import { cn } from "@/lib/utils";

const button = cva(
  "inline-flex items-center justify-center gap-2 rounded-md border px-3 py-1.5 font-medium whitespace-nowrap transition disabled:opacity-50",
  {
    variants: {
      look: {
        plain: "border-control bg-panel text-text hover:border-text",
        go: "border-accent bg-accent font-semibold text-on-accent hover:opacity-85",
        live: "border-live bg-live font-semibold text-on-live hover:opacity-85", // only what makes changes live
        danger: "border-stop bg-panel text-stop hover:alarm hover:border-transparent",
        quiet: "border-transparent text-muted hover:bg-panel hover:text-text",
      },
    },
    defaultVariants: { look: "plain" },
  },
);

type Props = ComponentProps<"button"> & VariantProps<typeof button> & { asChild?: boolean };

export function Button({ className, look, asChild, type = "button", ...props }: Props) {
  if (asChild) return <Slot.Root className={cn(button({ look }), className)} {...props} />;
  return <button type={type} className={cn(button({ look }), className)} {...props} />;
}
