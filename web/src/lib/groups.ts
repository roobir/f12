// The host groups in use: those of hosts, of invited hosts and of sites.
import { useDraft, useHosts } from "@/api/queries";

export const defaultGroup = "default";

export function useGroups(): string[] {
  const hosts = useHosts().data;
  const sites = useDraft().data?.sites;
  const all = new Set([defaultGroup]);
  for (const host of [...(hosts?.hosts ?? []), ...(hosts?.invited ?? [])]) all.add(host.group);
  for (const site of sites ?? []) for (const group of site.body.groups ?? []) all.add(group);
  return [...all].sort();
}
