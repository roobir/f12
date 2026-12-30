// What virtual patches do on one site, if that is not the same as on all sites.
import { Link } from "wouter";
import type { SiteWAF } from "@/api/model";
import { Field } from "./form";
import { Select } from "./ui/controls";

type Choice = NonNullable<SiteWAF["patches"]> | "";

export const choices: readonly (readonly [Choice, string])[] = [
  ["", "Like all sites"],
  ["block", "Block"],
  ["watch", "Watch"],
  ["off", "Off"],
];
const about: Record<Choice, string> = {
  "": "Each patch does what it does on all sites.",
  block: "Patches stop attacks here, whatever they do on other sites. A patch that you turned off by itself stays off.",
  watch:
    "Patches only report what they find on this site, and stop nobody. A patch that you turned off by itself stays off.",
  off: "Patches do nothing on this site.",
};

type Props = { waf: SiteWAF; onChange: (patches: SiteWAF["patches"]) => void };

export const PatchChoice = ({ waf, onChange }: Props) => (
  <Field
    label="Virtual patches"
    name="wafPatches"
    help={
      <>
        {about[waf.patches ?? ""]}{" "}
        <Link href="/patches" className="link">
          All patches
        </Link>
      </>
    }
  >
    {(c) => (
      <Select
        {...c}
        options={choices.filter(([choice]) => choice !== "off" || waf.mode !== "patches" || waf.patches === "off")}
        value={waf.patches ?? ""}
        onChange={(choice) => onChange((choice || undefined) as SiteWAF["patches"])}
      />
    )}
  </Field>
);
