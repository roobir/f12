// Everything the pages read, and the cache rules that keep them in step after a change.
import { QueryCache, QueryClient, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { complete } from "@/lib/defaults";
import type { AdminSignIn, SignInChoice } from "./admin-sign-in";
import { ApiError, call } from "./client";
import type { HostList } from "./control";
import type { CrowdSecStatus } from "./crowdsec";
import type { FlowEvent, Health } from "./health";
import type { ClientSecret } from "./identity";
import type { Kind, Stored } from "./model";
import type { LearningReport } from "./report";
import type { OpenRequest } from "./requests";
import type { FilterRules, RulesOffer } from "./rules";
import type { SyslogView } from "./syslog";
import type {
  Attack,
  AttackCount,
  AuditEntry,
  Certificate,
  Change,
  Offer,
  SecondFactor,
  Snapshot,
  Status,
  User,
} from "./types";

const notSignedIn = (error: unknown): boolean => error instanceof ApiError && error.status === 401;

/** When any request is refused because the session ended, the user is read again: see useMe. */
export function newQueryClient(): QueryClient {
  const queryCache = new QueryCache({
    onError: (error) => {
      if (notSignedIn(error)) client.invalidateQueries({ queryKey: ["me"] });
    },
  });
  const client = new QueryClient({
    queryCache,
    defaultOptions: {
      queries: {
        staleTime: 5_000,
        retry: (failures, error) =>
          failures < 2 && error instanceof ApiError && (error.status === 0 || error.status >= 500),
      },
    },
  });
  return client;
}

export const get = <T>(path: string, options: { every?: number; enabled?: boolean } = {}) => ({
  queryKey: [path],
  queryFn: () => call<T>("GET", path),
  refetchInterval: options.every,
  enabled: options.enabled,
});

/** Looks for a request until it is there: it can arrive a moment after the visitor saw its support ID. */
export const search = <T>(path: string, enabled: boolean) => ({
  queryKey: [path],
  queryFn: () => call<T[]>("GET", path),
  refetchInterval: (query: { state: { data?: T[] } }) => (query.state.data?.length ? (false as const) : 5_000),
  enabled,
});

/**
 * The signed-in user, or null. Being signed out is an answer and not an error: errors are cleared
 * while a query runs again, which would remove the sign-in form while someone is typing.
 */
export const useMe = () =>
  useQuery({
    queryKey: ["me"],
    queryFn: () =>
      call<User>("GET", "me").catch((error) => {
        if (notSignedIn(error)) return null;
        throw error;
      }),
  });
export const useSetup = (enabled: boolean) => useQuery(get<{ needed: boolean }>("setup", { enabled }));
export const useStatus = () => useQuery(get<Status>("status", { every: 10_000 }));
export const useHealth = () => useQuery(get<Health>("health", { every: 10_000 }));
/** "news" is "true" for news only, "false" for problems only, or empty for both. */
export function useEvents({ before = 0, news = "", group = "" }: { before?: number; news?: string; group?: string }) {
  const wanted = Object.entries({ before: before || "", news, group }).filter(([, value]) => value !== "");
  const query = new URLSearchParams(wanted.map(([name, value]) => [name, String(value)]));
  return useQuery(
    get<FlowEvent[]>(wanted.length ? `events?${query}` : "events", { every: before ? undefined : 15_000 }),
  );
}
export const useChanges = () => useQuery(get<Change[] | null>("changes", { every: 30_000 }));
export const useSnapshots = () => useQuery(get<Snapshot[] | null>("snapshots"));
export const useAudit = () => useQuery(get<AuditEntry[] | null>("audit"));
/** The request with this support ID, if the attack filter stored it. */
export const useAttackById = (id: string) => useQuery(search<Attack>(`attacks?request=${id}`, id !== ""));
/** A page of attacks, newest first. "before" continues after the last one of the previous page. */
export const useAttacks = (filter: { site: string; outcome: string; before: number }) => {
  const { site, outcome, before } = filter;
  const query = new URLSearchParams({
    ...(site && { site }),
    ...(outcome === "trial" ? { trial: "true" } : outcome && { blocked: outcome }),
  });
  if (before) query.set("before", String(before));
  return useQuery(get<Attack[]>(`attacks?${query}`, { every: before ? undefined : 5_000 }));
};
export const useAttackCounts = () => useQuery(get<AttackCount[]>("attacks/counts", { every: 30_000 }));
export const useLearningReport = (site: string) =>
  useQuery({ ...get<LearningReport>(`attacks/report/${site}`), staleTime: 60_000 });
export const useFilterRules = (enabled: boolean) => useQuery(get<FilterRules>("rules", { enabled, every: 30_000 }));
/** Like useOffer, for the rules of the attack filter. */
export const useRulesOffer = (enabled: boolean) =>
  useQuery({ ...get<RulesOffer>("rules/offer", { enabled }), staleTime: 60_000, retry: false });
export const useAdminSignIn = () => useQuery(get<AdminSignIn>("admin-sign-in"));
export const useSignInChoice = () => useQuery(get<SignInChoice>("session/provider"));
export const useUsers = () => useQuery(get<User[]>("users"));
export const useSecondFactor = () => useQuery(get<SecondFactor>("me/second-factor"));
export const useHosts = () => useQuery(get<HostList>("hosts", { every: 5_000 }));
/** Which client secrets are stored, without the secrets. */
export const useClientSecrets = (enabled: boolean) => useQuery(get<ClientSecret[]>("identity/secrets", { enabled }));
export const useSyslog = () => useQuery(get<SyslogView>("syslog", { every: 5_000 }));
export const useCrowdSec = () => useQuery(get<CrowdSecStatus>("crowdsec", { every: 5_000 }));
/** Asks the release source on the internet, so only when someone wants to know. */
export const useOffer = (enabled: boolean) =>
  // A click must not get an old answer; F12 asks at most once a minute.
  useQuery({ ...get<Offer>("update?again=1", { enabled }), staleTime: 60_000, retry: false });
/** The open request of a certificate, without its key. */
export const useRequest = (id: string) => useQuery(get<OpenRequest>(`certificates/${id}/request`));
export const useCertificates = () =>
  useQuery({
    ...get<Certificate[] | null>("certificates"),
    refetchInterval: (query) =>
      query.state.data?.some((c) => c.source === "acme" && c.status === "pending") ? 3_000 : 60_000,
  });

export type Draft = { [K in Kind]: Stored<K>[] };

function group(objects: Stored[] | null): Draft {
  const draft: Draft = {
    sites: [],
    pools: [],
    monitors: [],
    rewrites: [],
    tls: [],
    waf: [],
    apps: [],
    endpoints: [],
    scripts: [],
    identity: [],
    settings: [],
  };
  for (const object of objects ?? []) (draft[object.kind] as Stored[] | undefined)?.push(complete(object));
  return draft;
}

export const useDraft = () => useQuery({ ...get<Stored[] | null>("draft"), select: group });

/**
 * An action that changes something on the server; afterwards everything on screen is read again.
 * Answers are not kept, as they can hold a new password.
 */
export function useAction<Input = void, Result = unknown>(run: (input: Input) => Promise<Result>) {
  const client = useQueryClient();
  return useMutation<Result, Error, Input>({ mutationFn: run, gcTime: 0, onSettled: () => client.invalidateQueries() });
}

/** Saves and removes objects of the draft. Removing comes last, once nothing refers to them. */
export async function saveDraft({ save, remove = [] }: { save: Stored[]; remove?: Stored[] }): Promise<void> {
  if (save.length > 0) await call("PUT", "draft", save);
  for (const object of remove) await call("DELETE", `draft/${object.kind}/${object.id}?version=${object.version}`);
}
