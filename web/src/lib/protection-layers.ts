// The layers of protection in the order in which a request passes them, with what each is for.
import type { Draft } from "@/api/queries";
import { patchModes } from "./patches";
import { type Shield, shieldOf } from "./protection";
import { count } from "./utils";

export type Layer = {
  step?: number; // without one, it is a part of the attack filter
  name: string;
  asks: string;
  about: string;
  on: boolean;
  state: string;
  href: string;
};

export function layersOf(draft: Draft): Layer[] {
  const sites = draft.sites.filter((s) => s.body.enabled);
  const shields = sites.map((s) => shieldOf(s.body, draft));
  const having = (test: (s: Shield) => unknown) => shields.filter(test).length;
  const some = (test: (s: Shield) => unknown) => {
    const n = having(test);
    return { on: n > 0, state: `${n} of ${count(sites.length, "site")}` };
  };
  const filter = (["block", "learn", "patches", ""] as const)
    .map(
      (mode) =>
        [
          having((s) => s.open && s.filter === mode),
          { block: "block", learn: "learn", patches: "only patch", "": "off" }[mode],
        ] as const,
    )
    .filter(([n]) => n > 0)
    .map(([n, name]) => `${n} ${name}`)
    .join(", ");
  const everywhere = draft.settings[0]?.body.patches?.new ?? "watch";
  const crowdSec = Boolean(draft.settings[0]?.body.crowdSec?.mode);
  const patched = having((s) => s.patches !== "Off");
  return [
    {
      step: 1,
      name: "CrowdSec",
      asks: "Who is calling?",
      href: "/crowdsec",
      about: "Keeps out addresses that attack others on the internet.",
      ...(crowdSec ? some((s) => s.crowdSec) : { on: false, state: "Off" }),
    },
    {
      step: 2,
      name: "Networks and limits",
      asks: "May they, and how often?",
      href: "/sites",
      about: "Lets in only the networks you name, and slows down visitors who ask too much. You set both on each site.",
      ...some((s) => s.limits),
    },
    {
      step: 3,
      name: "Attack filter",
      asks: "Does the request look like an attack?",
      href: "/attacks",
      about: "The four parts below work together here. Start with Learning, then change to Blocking.",
      on: having((s) => s.filter !== "") > 0,
      state: filter || "No sites",
    },
    {
      name: "Filter profile",
      asks: "How strict?",
      href: "/waf",
      about: "How suspicious the filter is. The F12 default fits most sites.",
      on: having((s) => s.filter !== "") > 0,
      state: draft.waf.length > 0 ? `${count(draft.waf.length, "profile")} of your own` : "F12 default",
    },
    {
      name: "Virtual patches",
      asks: "Is it a known flaw?",
      href: "/patches",
      about: "Stops attacks on single known flaws, until you have updated the app.",
      on: patched > 0,
      state: `${patchModes.find(([mode]) => mode === everywhere)?.[1] ?? "Off"} by default, in use on ${count(patched, "site")}`,
    },
    {
      name: "Apps",
      asks: "Which app is behind it?",
      href: "/apps",
      about: "Avoids false alarms for apps such as Nextcloud or Git.",
      ...some((s) => s.app),
    },
    {
      name: "Endpoints",
      asks: "Does the app have this address?",
      href: "/endpoints",
      about: "Says which addresses an app has, and reports or refuses the rest. For APIs and apps you know well.",
      ...some((s) => s.endpoints),
    },
    {
      step: 4,
      name: "Sign-in",
      asks: "Who is it?",
      href: "/identity",
      about: "Asks people to sign in before they reach the app.",
      ...some((s) => s.signIn),
    },
  ];
}
