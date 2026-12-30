// Which endpoints of a list are shown, and in what order.
import type { Endpoint } from "@/api/endpoints";
import { matches } from "./endpoints";

export const orders = [
  ["list", "As in the list"],
  ["path", "By path"],
  ["method", "By method"],
] as const;
export type Order = (typeof orders)[number][0];

export const states = [
  ["all", "All"],
  ["learning", "Learning"],
  ["force", "In force"],
] as const;
export type Shown = (typeof states)[number][0];

export type Row = readonly [endpoint: Endpoint, at: number];
/** The endpoint that is open stays where it is while somebody changes its path. */
export type Open = { at: number; was: Endpoint } | null;

export function arrange(all: Endpoint[], typed: string, shown: Shown, order: Order, open: Open): Row[] {
  const rows = all
    .map((e, at) => [e, at] as const)
    .filter(
      ([e, at]) =>
        at === open?.at || (matches(e, typed) && (shown === "all" || (shown === "learning") === Boolean(e.learning))),
    );
  if (order === "list") return rows;
  const now = ([e, at]: Row) => (at === open?.at ? open.was : e);
  const text = (row: Row) => {
    const { path, methods } = now(row);
    return order === "path" ? path : `${methods[0] ?? ""} ${path}`;
  };
  return rows.toSorted((a, b) => text(a).localeCompare(text(b), "en", { numeric: true }));
}

/** Puts back what was removed, each where it was. */
export const putBack = (all: Endpoint[], removed: Row[]): Endpoint[] =>
  removed.toSorted((a, b) => a[1] - b[1]).reduce((list, [e, at]) => list.toSpliced(at, 0, e), all);
