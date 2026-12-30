// Which sites use virtual patches: the choice for all of them, and for each one that differs.
import { Link } from "wouter";
import type { SiteWAF, Stored } from "@/api/model";
import type { PatchMode } from "@/api/patches";
import { patchModes } from "@/lib/patches";
import { Field } from "./form";
import { choices } from "./patch-choice";
import { Select } from "./ui/controls";

type Props = {
  everywhere: PatchMode;
  sites: Stored<"sites">[];
  disabled: boolean;
  onEverywhere: (mode: PatchMode) => void;
  onSite: (site: Stored<"sites">, patches: SiteWAF["patches"]) => void;
};

const about: Record<PatchMode, string> = {
  off: "Patches do nothing, except on the sites that you switch on below.",
  watch: "Patches report what they find, and stop nobody. After some days without harmless requests, choose Block.",
  block: "Patches stop attacks. Those that can also stop harmless requests only watch, until you decide otherwise.",
};

export function PatchSites({ everywhere, sites, disabled, onEverywhere, onSite }: Props) {
  const filtered = sites.filter((s) => s.body.waf.mode !== "");
  const without = sites.length - filtered.length;
  return (
    <div>
      <Field label="On all sites" name="newPatches" help={about[everywhere]}>
        {(c) => (
          <Select
            {...c}
            disabled={disabled}
            options={patchModes}
            value={everywhere}
            onChange={(mode) => onEverywhere(mode as PatchMode)}
          />
        )}
      </Field>
      {filtered.length > 0 && (
        <ul className="mt-4 max-h-72 overflow-y-auto rounded-md border" aria-label="Choices of the sites">
          {filtered.map((s) => (
            <li
              key={s.id}
              className="grid grid-cols-[minmax(0,1fr)_9rem] items-center gap-3 border-t px-3 py-1.5 first:border-t-0"
            >
              <Link href={`/sites/${s.id}`} className="link truncate">
                {s.body.name}
              </Link>
              <Select
                aria-label={`Virtual patches on ${s.body.name}`}
                disabled={disabled}
                options={choices.filter(([choice]) => choice !== "off" || s.body.waf.mode !== "patches")}
                value={s.body.waf.patches ?? ""}
                onChange={(choice) => onSite(s, (choice || undefined) as SiteWAF["patches"])}
              />
            </li>
          ))}
        </ul>
      )}
      {without > 0 && (
        <p className="mt-2 text-[13px] text-muted">
          {without === 1 ? "One site has" : `${without} sites have`} no attack filter, and so no patches.
        </p>
      )}
    </div>
  );
}
