// What a request to a site passes, in order, from the visitor to the servers.
import type { ReactNode } from "react";
import { sentence } from "@/api/client";
import { type SitePath, stateNames } from "@/lib/site-view";
import { cn } from "@/lib/utils";
import { State } from "./state";

const filters = { "": "", learn: "Learning", block: "Blocking", patches: "Virtual patches" };
const shown = 3; // servers by name

export function SiteSteps({ path, maintenance }: { path: SitePath; maintenance: boolean }) {
  const { members } = path;
  return (
    <ol aria-label="What a request passes" className="flex flex-col gap-0.5 md:flex-row @[120rem]:col-span-full">
      <Step name="Visitors">{path.secure ? "HTTPS" : "TCP"}</Step>
      <Step name="Attack filter">{filters[path.filter]}</Step>
      <Step name="Sign-in">{path.signIn && "Required"}</Step>
      {maintenance ? (
        <Step name="Answer">Maintenance page</Step>
      ) : (
        <>
          <Step name="Host rewrite">{path.rewriteTo}</Step>
          <Step name={`Pool ${path.pool}`} wide>
            {members.slice(0, shown).map((m) => (
              <span key={m.name} className="block truncate text-sm">
                <State state={m.state}>
                  {m.name} <span className="text-muted">{stateNames[m.state]}</span>
                </State>
                {m.why && <span className="block pl-5 text-[13px] whitespace-normal text-stop">{sentence(m.why)}</span>}
              </span>
            ))}
            {members.length > shown && <span className="text-sm text-muted">and {members.length - shown} more</span>}
          </Step>
        </>
      )}
    </ol>
  );
}

const Step = ({ name, wide, children }: { name: string; wide?: boolean; children: ReactNode }) => (
  <li className={cn("frame min-w-0 px-3.5 py-2.5", wide ? "md:flex-[2]" : "md:flex-1", !children && "text-muted")}>
    <span className="label block">{name}</span>
    <span className="block truncate text-[15px] font-medium">{children || "None"}</span>
  </li>
);
