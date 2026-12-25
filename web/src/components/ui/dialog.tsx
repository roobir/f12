// Dialogs, on top of Radix for focus and keyboard behaviour.
import { Dialog as Radix } from "radix-ui";
import type { ReactNode } from "react";
import { cn } from "@/lib/utils";

type Props = {
  title: string;
  open: boolean;
  onClose: () => void;
  children: ReactNode;
  description?: ReactNode;
  wide?: boolean;
};

/** A modal window. Escape and a click outside close it; focus stays inside and returns afterwards. */
export const Dialog = ({ title, description, open, onClose, children, wide }: Props) => (
  <Radix.Root open={open} onOpenChange={(next) => !next && onClose()}>
    <Radix.Portal>
      <Radix.Overlay className="fixed inset-0 z-40 bg-canvas/80" />
      <Radix.Content
        className={cn(
          "fixed top-1/2 left-1/2 z-50 frame fixed! -translate-1/2 shadow-[0_16px_56px_rgb(0_0_0/0.45)]",
          wide ? "w-[min(1240px,calc(100vw-2rem))]" : "w-[min(560px,calc(100vw-2rem))]",
        )}
        {...(description ? {} : { "aria-describedby": undefined })}
      >
        <div className="max-h-[90vh] overflow-y-auto p-5">
          <Radix.Title className="text-base font-semibold">{title}</Radix.Title>
          {description && <Radix.Description className="mt-1 text-muted">{description}</Radix.Description>}
          <div className="mt-4">{children}</div>
        </div>
      </Radix.Content>
    </Radix.Portal>
  </Radix.Root>
);
