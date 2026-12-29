// One virtual patch: what it stops, what it found, and what it does.
import type { Patch, PatchCounts, PatchMode } from "@/api/patches";
import { patchModes } from "@/lib/patches";
import { count, when } from "@/lib/utils";
import { Select } from "./ui/controls";

type Props = {
  patch: Patch;
  mode: PatchMode;
  found?: PatchCounts[string];
  disabled: boolean;
  onChange: (mode: PatchMode) => void;
};

export const PatchRow = ({ patch: p, mode, found, disabled, onChange }: Props) => (
  <li className="grid items-start gap-x-4 gap-y-2 border-t px-4 py-3 first:border-t-0 sm:grid-cols-[minmax(0,1fr)_8rem]">
    <details className="min-w-0">
      <summary className="cursor-pointer">
        <span className="font-medium">{p.product}</span> <span>{p.effect}</span>{" "}
        <code className="text-muted">{p.id}</code>
        {found && (
          <span className="mt-0.5 block text-[13px] text-muted">
            Found {count(found.requests, "request")} in 30 days, {found.blocked} blocked. Last:{" "}
            {when(found.last / 1000)}
          </span>
        )}
      </summary>
      <div className="mt-2 grid max-w-prose gap-2 text-[13px]">
        <p>{p.about}</p>
        {p.caution && <p>Can stop harmless requests, so it only blocks if you choose that here. {p.caution}</p>}
        <p>
          <a href={p.source} target="_blank" rel="noreferrer" className="link">
            About this flaw
          </a>{" "}
          <span className="text-muted">
            Rule <code>{p.rule}</code>
          </span>
        </p>
      </div>
    </details>
    <Select
      aria-label={`What the patch for ${p.id} does`}
      disabled={disabled}
      options={patchModes}
      value={mode}
      onChange={(value) => onChange(value as PatchMode)}
    />
  </li>
);
