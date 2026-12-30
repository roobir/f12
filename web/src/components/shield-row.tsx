// What protects one site, as a row of the table on the Protection page.
import type { ReactNode } from "react";
import { Link } from "wouter";
import { useBuiltInApps } from "@/api/apps";
import type { Site } from "@/api/model";
import type { Draft } from "@/api/queries";
import type { AttackCount } from "@/api/types";
import { filterNames, nextStep, shieldOf } from "@/lib/protection";
import { useAllowed } from "@/lib/roles";
import { State } from "./state";
import { Button } from "./ui/button";

type Props = { site: Site; draft: Draft; counts: AttackCount | undefined };

export function ShieldRow({ site, draft, counts }: Props) {
  const shield = shieldOf(site, draft);
  const next = nextStep(site, shield, counts);
  const auditor = useAllowed("auditor");
  const apps = [...(useBuiltInApps().data ?? []), ...draft.apps.map((a) => a.body)];
  const app = shield.app && (apps.find((a) => a.id === shield.app)?.name ?? shield.app);
  const only = (cell: ReactNode) => (shield.open ? cell : <span className="text-muted">-</span>);
  const reachable = next.href && (auditor || !next.href.startsWith("/attacks"));
  return (
    <tr>
      <td>
        <Link href={`/sites/${site.id}`} className="font-medium hover:underline">
          {site.name}
        </Link>
      </td>
      <td>{yes(shield.crowdSec, "On", "Off")}</td>
      <td className="whitespace-nowrap">
        {only(
          <State state={shield.filter === "" ? "unknown" : shield.filter === "learn" ? "draining" : "healthy"}>
            {filterNames[shield.filter]}
          </State>,
        )}
      </td>
      <td>{only(yes(shield.patches !== "Off", shield.patches, "Off"))}</td>
      <td>{only(yes(app, app, "None"))}</td>
      <td>{only(yes(shield.endpoints, shield.endpoints, "None"))}</td>
      <td>{only(yes(shield.signIn, "On", "Off"))}</td>
      <td className={next.href ? "min-w-56" : "min-w-56 text-muted"}>{next.text}</td>
      <td className="text-right whitespace-nowrap">
        {reachable && (
          <Button asChild>
            <Link href={next.href ?? ""}>{next.label}</Link>
          </Button>
        )}
      </td>
    </tr>
  );
}

const yes = (on: unknown, name: ReactNode, otherwise: string) => (
  <State state={on ? "healthy" : "unknown"}>{on ? name : otherwise}</State>
);
