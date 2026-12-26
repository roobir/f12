// The export of events to a syslog server.
import { call } from "./client";

export type Syslog = {
  enabled: boolean;
  host: string;
  port: number;
  protocol: "udp" | "tcp" | "tls";
  format: "rfc5424" | "json";
  /** Replaces the public authorities, for TLS. */
  caPem?: string;
  events: boolean;
  attacks: boolean;
  /** Attacks with the text that a rule matched. */
  matches: boolean;
  audit: boolean;
  requests: boolean;
};

/** Counts begin when F12 starts. */
export type SyslogStatus = { sent: number; dropped: number; problem?: string; since?: number; lastAt?: number };
export type SyslogView = { settings: Syslog; status: SyslogStatus };

export const saveSyslog = (settings: Syslog): Promise<unknown> => call("PUT", "syslog", settings);

/** Sends one message with settings that need not be saved. */
export const testSyslog = (settings: Syslog): Promise<unknown> => call("POST", "syslog/test", settings);
