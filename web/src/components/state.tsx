// States always have a shape and a word, never only a colour.
import type { ReactNode } from "react";
import { cn } from "@/lib/utils";

const shapes = {
  healthy: { color: "text-ok", shape: <circle cx="6" cy="6" r="5" fill="currentColor" /> },
  draining: {
    color: "text-pending",
    shape: (
      <>
        <circle cx="6" cy="6" r="4.5" fill="none" stroke="currentColor" strokeWidth="1.5" />
        <path d="M6 1.5a4.5 4.5 0 0 0 0 9z" fill="currentColor" />
      </>
    ),
  },
  offline: { color: "text-muted", shape: <rect x="1.5" y="1.5" width="9" height="9" fill="currentColor" /> },
  failed: { color: "text-stop", shape: <path d="M6 .8 11.6 11H.4z" fill="currentColor" /> },
  blocked: {
    color: "text-traffic",
    shape: <path d="M6 .5 11 2.3v3.6c0 2.7-2 4.7-5 5.6-3-.9-5-2.9-5-5.6V2.3z" fill="currentColor" />,
  },
  unchecked: {
    color: "text-muted",
    shape: (
      <>
        <circle cx="6" cy="6" r="4.5" fill="none" stroke="currentColor" strokeWidth="1.5" strokeDasharray="2.4 1.8" />
        <circle cx="6" cy="6" r="1.4" fill="currentColor" />
      </>
    ),
  },
  unknown: {
    color: "text-muted",
    shape: <circle cx="6" cy="6" r="4.5" fill="none" stroke="currentColor" strokeWidth="1.5" />,
  },
};
export type StateName = keyof typeof shapes;

export const State = ({ state, children }: { state: StateName; children: ReactNode }) => (
  <span className="inline-flex items-center gap-2">
    <svg viewBox="0 0 12 12" className={cn("size-3 flex-none", shapes[state].color)} aria-hidden="true">
      {shapes[state].shape}
    </svg>
    <span>{children}</span>
  </span>
);
