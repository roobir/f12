// The packages of the base system that have an update, those that close a gap first.
import type { BaseStatus } from "@/api/base";
import { count } from "@/lib/utils";

export const BasePackages = ({ packages }: { packages: BaseStatus["packages"] }) => (
  <details open={packages.length <= 12}>
    <summary className="cursor-pointer font-medium">{count(packages.length, "package")} with an update</summary>
    <ul className="mt-2 max-h-64 overflow-auto rounded-md border">
      {packages
        .toSorted((a, b) => Number(b.security ?? false) - Number(a.security ?? false))
        .map((p) => (
          <li key={p.name} className="flex flex-wrap gap-x-3 border-t px-3 py-1.5 first:border-t-0">
            <span className="font-medium">{p.name}</span>
            <code className="text-muted">
              {p.from ? `${p.from} to ` : "new: "}
              {p.to}
            </code>
            {p.security && <span className="ml-auto text-stop">Security</span>}
          </li>
        ))}
    </ul>
  </details>
);
