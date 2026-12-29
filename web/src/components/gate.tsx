// The pages before one is signed in: a single panel. Signing in has a picture of what F12 does above it.
import type { ReactNode } from "react";
import { cn } from "@/lib/utils";
import { GateFlow } from "./gate-flow";
import { Logo } from "./logo";
import { ThemePicker } from "./theme-picker";

type Props = {
  title: string;
  about?: string;
  action?: ReactNode;
  wide?: boolean;
  picture?: boolean;
  children: ReactNode;
};

export const Gate = ({ title, about, action, wide, picture, children }: Props) => (
  <main className="grid min-h-screen place-content-center justify-items-center gap-5 overflow-x-clip p-4">
    <title>{title.endsWith("F12") ? title : `${title} - F12`}</title>
    {picture && <GateFlow />}
    <div className={cn("frame w-[calc(100vw-2rem)] p-7", wide ? "max-w-lg" : "max-w-sm")}>
      {!picture && (
        <div className="mb-6 flex items-start justify-between">
          <Logo />
          {action}
        </div>
      )}
      <h1 className="text-[22px] font-medium tracking-[-0.02em]">{title}</h1>
      {about && <p className="mt-1 text-muted">{about}</p>}
      <div className="mt-5">{children}</div>
    </div>
    <ThemePicker />
  </main>
);
