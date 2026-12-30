// What a host is busy with: the parts of F12, the network, and what fills the disk.
import type { Machine, Series } from "@/api/figures";
import { bytes, cn } from "@/lib/utils";
import { Card, TableBody } from "./layout";
import { MiniLine } from "./mini-line";

const processes = {
  proxy: ["Envoy with the attack filter", "Carries and checks the traffic"],
  f12: ["F12", "This interface, settings and certificates"],
  launcher: ["Launcher", "Starts the others and installs updates"],
} as const;

type Props = { now: Machine; past: Series | undefined; time: string };

export const Processes = ({ now, past, time }: Props) => (
  <Card title="Processes" flush action={<span className="text-[13px] text-muted">Each line has its own scale</span>}>
    {now.processes?.length ? (
      <TableBody head={["Process", "Processor", `Processor, ${time}`, "Memory", `Memory, ${time}`]}>
        {now.processes.map((p) => (
          <tr key={p.name}>
            <td>
              <span className="font-medium">{processes[p.name][0]}</span>
              <span className="block text-[13px] text-muted">{processes[p.name][1]}</span>
            </td>
            <td className="whitespace-nowrap">{p.cpu.toFixed(1)}% of a core</td>
            <td>
              <MiniLine series={past} name={`${p.name}.cpu`} />
            </td>
            <td className="whitespace-nowrap">{bytes(p.memory)}</td>
            <td>
              <MiniLine series={past} name={`${p.name}.memory`} />
            </td>
          </tr>
        ))}
      </TableBody>
    ) : (
      <p className="p-5 text-muted">This system does not show its processes.</p>
    )}
  </Card>
);

export function NetworkFigures({ now: { network, connections }, past, time }: Props) {
  const rows = [
    ["in", "In", network && `${bytes(network.in)}/s`],
    ["out", "Out", network && `${bytes(network.out)}/s`],
    ["connections", "Open connections", connections?.toLocaleString("en")],
  ] as const;
  return (
    <Card title="Network" flush>
      <TableBody head={["", "Now", `The ${time}`]}>
        {rows.map(([name, label, value]) => (
          <tr key={name}>
            <td>{label}</td>
            <td className="font-medium whitespace-nowrap">{value ?? "Not known"}</td>
            <td>
              <MiniLine series={past} name={name} />
            </td>
          </tr>
        ))}
      </TableBody>
    </Card>
  );
}

const parts: Record<string, string> = {
  settings: "Settings, with copies from before updates",
  attacks: "Attack events",
  figures: "Figures over time",
  programs: "F12 itself, and the version before it",
  other: "Other",
};
const shades = ["", "opacity-75", "opacity-60", "opacity-45", "opacity-30"];

export function DiskParts({ now }: { now: Machine }) {
  const list = now.parts ?? [];
  const all = list.reduce((sum, p) => sum + p.size, 0);
  return (
    <Card title="Disk used by F12" action={<span className="font-medium">{bytes(all)}</span>}>
      <div className="mb-4 flex h-3.5 gap-0.5" aria-hidden="true">
        {list.map((p, i) => (
          <div key={p.name} className={cn("rounded-sm bg-traffic", shades[i])} style={{ flex: p.size }} />
        ))}
      </div>
      <dl className="grid gap-2">
        {list.map((p, i) => (
          <div key={p.name} className="flex justify-between gap-4">
            <dt className="flex items-center gap-2">
              <i className={cn("size-2.5 flex-none rounded-sm bg-traffic", shades[i])} aria-hidden="true" />
              {parts[p.name] ?? p.name}
            </dt>
            <dd className="whitespace-nowrap">{bytes(p.size)}</dd>
          </div>
        ))}
      </dl>
      <p className="mt-4 text-[13px] text-muted">
        F12 tidies up by itself: attack events go after 30 days, figures after 90, and old versions with the next
        update.
      </p>
    </Card>
  );
}
