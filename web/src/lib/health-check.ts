// The simple health check that a new pool gets: whether its servers accept connections. It asks for no page, so it is
// right for every app, also for one that wants people to sign in first.
import type { Stored } from "@/api/model";
import type { Draft } from "@/api/queries";
import { create } from "./defaults";

/** The first monitor that only connects, or a new one that has to be saved too. */
export function simpleCheck(monitors: Stored<"monitors">[]): { monitor: Stored<"monitors">; isNew: boolean } {
  const known = monitors.find((m) => m.body.kind === "tcp");
  if (known) return { monitor: known, isNew: false };
  return { monitor: create("monitors", { name: "Accepts connections", kind: "tcp" }), isNew: true };
}

/** A new pool with the simple check, unless somebody chose another one or, with an empty text, none. */
export function withCheck(pool: Stored<"pools">, draft: Draft): Stored[] {
  if (pool.version > 0 || pool.body.monitorId !== undefined) return [pool];
  const { monitor, isNew } = simpleCheck(draft.monitors);
  const checked = { ...pool, body: { ...pool.body, monitorId: monitor.id } };
  return isNew ? [checked, monitor] : [checked];
}

/** Pools without any check, of which F12 cannot say whether they work. */
export const unchecked = (draft: Draft): Stored<"pools">[] =>
  draft.pools.filter((p) => !p.body.monitorId && !p.body.outlier?.enabled);

/** What to save so that every pool is checked. */
export function checkAll(draft: Draft): Stored[] {
  const { monitor, isNew } = simpleCheck(draft.monitors);
  const pools = unchecked(draft).map((p) => ({ ...p, body: { ...p.body, monitorId: monitor.id } }));
  return isNew ? [monitor, ...pools] : pools;
}
