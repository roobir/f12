// The top of the dashboard: whether anything needs somebody, in words and a colour.
import type { ReactNode } from "react";
import { cn } from "@/lib/utils";
import { Shield } from "./outcome";

/** Without news it promises nothing, so it has no colour. */
export type Mood = "fine" | "trouble" | "no news";
const looks: Record<Mood, [frame: string, icon: string]> = {
  fine: ["border-ok/25 bg-ok/10", "text-ok"],
  trouble: ["border-stop/30 bg-stop/10", "text-stop"],
  "no news": ["bg-card", "text-muted"],
};

type Props = { mood: Mood; headline: string; about?: ReactNode; action?: ReactNode };

export function StatusBanner({ mood, headline, about, action }: Props) {
  const [frame, icon] = looks[mood];
  return (
    <div
      className={cn("flex flex-wrap items-center justify-between gap-x-6 gap-y-3 rounded-xl border px-5 py-4", frame)}
    >
      <div className="flex items-center gap-4">
        <Shield tick={mood === "fine"} className={cn("size-8 flex-none", icon)} />
        <div>
          <h1 className="text-xl leading-tight font-semibold text-balance">{headline}</h1>
          {about && <p className="mt-1 text-[13px] text-muted">{about}</p>}
        </div>
      </div>
      {action}
    </div>
  );
}
