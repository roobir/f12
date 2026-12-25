// What happened to a request that looked like an attack.
import { State } from "./state";

export const Outcome = ({ blocked }: { blocked: boolean }) =>
  blocked ? (
    <span className="inline-flex items-center gap-1.5 rounded-full border border-stop/25 bg-stop/10 px-2.5 py-0.5 text-xs font-medium text-stop">
      <Shield />
      Blocked
    </span>
  ) : (
    <State state="unknown">Only reported</State>
  );

/** A shield, with a tick in it where something is fine. */
export const Shield = ({ tick, className = "size-3" }: { tick?: boolean; className?: string }) => (
  <svg
    viewBox="0 0 16 16"
    className={className}
    fill="none"
    stroke="currentColor"
    strokeWidth="1.500"
    strokeLinejoin="round"
    aria-hidden="true"
  >
    <path d="M8 1.500 13.500 3.500v4c0 3.400-2.200 5.800-5.500 7-3.300-1.200-5.500-3.600-5.500-7v-4z" />
    {tick && <path d="m5.500 7.900 1.900 1.900 3.300-3.600" strokeLinecap="round" />}
  </svg>
);
