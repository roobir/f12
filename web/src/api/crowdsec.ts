// CrowdSec: a server that knows addresses with a bad reputation.
import { call } from "./client";

export type CrowdSec = {
  /** "watch" only counts requests from listed addresses. */
  mode: "" | "watch" | "block";
  url: string;
  caPem?: string;
  neverBlock: string[];
};

/** How the running settings are doing. keyStored is about the address in the draft. */
export type CrowdSecStatus = {
  on: boolean;
  connected: boolean;
  addresses: number;
  lastNews: number;
  problem?: string;
  /** The server has more blocks than F12 takes. */
  full?: boolean;
  /** Networks that F12 leaves out, because they are too large. */
  wide?: number;
  keyStored: boolean;
};

/** Without a key, F12 uses the one it has for this address. */
export const testCrowdSec = ({ url, caPem }: CrowdSec, key: string): Promise<unknown> =>
  call("POST", "crowdsec/check", { url, caPem, key });

/** The key is only ever sent to the address it was entered for. */
export const setCrowdSecKey = (url: string, key: string): Promise<unknown> => call("PUT", "crowdsec/key", { url, key });
