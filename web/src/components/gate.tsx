// The pages before one is signed in: a single panel.
import type { ReactNode } from "react";
import { cn } from "@/lib/utils";
import { Logo } from "./logo";
import { ThemePicker } from "./theme-picker";

type Props = { title: string; about?: string; action?: ReactNode; wide?: boolean; children: ReactNode };

export const Gate = ({ title, about, action, wide, children }: Props) => (
  <main className="grid min-h-screen place-content-center justify-items-center gap-5 p-4">
    <title>{title.endsWith("F12") ? title : `${title} - F12`}</title>
    <div className={cn("frame w-[calc(100vw-2rem)] p-7", wide ? "max-w-lg" : "max-w-sm")}>
      <div className="flex items-start justify-between">
        <Logo />
        {action}
      </div>
      <h1 className="mt-6 text-[22px] font-medium tracking-[-0.02em]">{title}</h1>
      {about && <p className="mt-1 text-muted">{about}</p>}
      <div className="mt-5">{children}</div>
    </div>
    <ThemePicker />
  </main>
);
