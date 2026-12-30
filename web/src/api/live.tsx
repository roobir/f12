// One stream of live figures for the whole page.
import { useQueryClient } from "@tanstack/react-query";
import { createContext, type ReactNode, useContext, useEffect, useState } from "react";
import { fill, type Moment, type Point, remember } from "./history";
import type { Sample } from "./types";

const Live = createContext<Sample | null>(null);
const Past = createContext<Point[]>([]);

/** The latest sample, or null while there is no connection. */
export const useLive = (): Sample | null => useContext(Live);

/** All sites together over the last minutes. */
export const useLiveHistory = (): Point[] => useContext(Past);

const retryAfter = 3_000;

export function LiveProvider({ children }: { children: ReactNode }) {
  const [sample, setSample] = useState<Sample | null>(null);
  const [points, setPoints] = useState<Point[]>([]);
  const client = useQueryClient();
  useEffect(() => {
    let source: EventSource;
    let timer: ReturnType<typeof setTimeout>;
    const connect = () => {
      source = new EventSource("/api/v1/live");
      source.onmessage = (event) => {
        const next: Sample = JSON.parse(event.data);
        setSample(next);
        setPoints((known) => remember(known, next));
      };
      source.addEventListener("past", (event) => {
        const past: Moment[] = JSON.parse(event.data);
        setPoints((known) => fill(known, past ?? []));
      });
      source.onerror = () => {
        setSample(null); // old figures must not look current
        source.close();
        client.invalidateQueries({ queryKey: ["me"] }); // the session may have ended
        timer = setTimeout(connect, retryAfter);
      };
    };
    const disconnect = () => {
      clearTimeout(timer);
      source.close();
    };
    // Browsers keep a page that was left for the back button, and its stream would stay open.
    const restored = (event: PageTransitionEvent) => event.persisted && connect();
    connect();
    window.addEventListener("pagehide", disconnect);
    window.addEventListener("pageshow", restored);
    return () => {
      window.removeEventListener("pagehide", disconnect);
      window.removeEventListener("pageshow", restored);
      disconnect();
    };
  }, [client]);
  return (
    <Live value={sample}>
      <Past value={points}>{children}</Past>
    </Live>
  );
}
