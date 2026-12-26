// Reads what a host says about its proxy engine, such as "envoy-1.40.2-coraza-3.9.0".
export type Engine = { envoy: string; filter: string };

export function readEngine(text: string | undefined): Engine | null {
  const found = /^envoy-([\w.]+)-coraza-([\w.]+)$/.exec(text ?? "");
  return found?.[1] && found[2] ? { envoy: found[1], filter: found[2] } : null;
}

export function engineName(text: string | undefined): string {
  const engine = readEngine(text);
  return engine ? `Envoy ${engine.envoy}, filter ${engine.filter}` : text || "Unknown engine";
}
