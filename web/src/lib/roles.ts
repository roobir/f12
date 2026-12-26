// What the signed-in user may do. The server decides; this only hides what it would refuse.
import { useMe } from "@/api/queries";
import type { Role } from "@/api/types";

const rank: Record<Role, number> = { reader: 1, auditor: 2, operator: 3, admin: 4 };

/** Each role includes the rights of the ones before it. */
export const roles: readonly { value: Role; label: string; about: string }[] = [
  { value: "reader", label: "Reader", about: "Sees sites, certificates and live traffic." },
  { value: "auditor", label: "Auditor", about: "Also reads the audit log and blocked attacks." },
  { value: "operator", label: "Operator", about: "Also changes and publishes sites, and orders certificates." },
  { value: "admin", label: "Administrator", about: "Also manages users, updates and the DNS provider." },
];

export const roleName = (role: Role): string => roles.find((r) => r.value === role)?.label ?? role;

export function useAllowed(need: Role): boolean {
  const { data } = useMe();
  return !!data && rank[data.role] >= rank[need];
}

const pages: Record<string, Role> = {
  "/audit": "auditor",
  "/attacks": "auditor",
  "/users": "admin",
  "/syslog": "admin",
};

/** Whether a page is worth a link for this role. */
export const mayOpen = (path: string, role: Role | undefined): boolean =>
  !!role && rank[role] >= rank[pages[path] ?? "reader"];
