// Which host carries how much of a site. Only shown when several hosts carry traffic.
import type { LiveShare } from "@/api/types";
import { cn, perSecond } from "@/lib/utils";
import { Card } from "./layout";

export function SiteHosts({ shares }: { shares: LiveShare[] }) {
  const all = shares.reduce((sum, s) => sum + s.perSecond, 0);
  return (
    <Card title="Hosts">
      <table className="w-full">
        <thead>
          <tr className="label text-left">
            <th className="pb-2 font-normal">Host</th>
            <th className="w-1/2 pb-2 font-normal">Share</th>
            <th className="pb-2 text-right font-normal">Requests/s</th>
            <th className="pb-2 text-right font-normal">Errors/s</th>
          </tr>
        </thead>
        <tbody>
          {shares.map((s) => {
            const share = all > 0 ? Math.round((100 * s.perSecond) / all) : 0;
            return (
              <tr key={s.host} className="border-t">
                <th scope="row" className="py-2 pr-4 text-left font-medium">
                  {s.host || "This host"}
                </th>
                <td className="py-2 pr-4">
                  <span className="flex items-center gap-3">
                    <span className="h-1.5 flex-1 bg-panel" aria-hidden>
                      <span className="block h-full bg-traffic" style={{ width: `${share}%` }} />
                    </span>
                    <span className="w-11 text-right">{share}%</span>
                  </span>
                </td>
                <td className="py-2 text-right">{perSecond(s.perSecond)}</td>
                <td className={cn("py-2 text-right", s.errorsPerSecond > 0 && "text-stop")}>
                  {perSecond(s.errorsPerSecond)}
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </Card>
  );
}
