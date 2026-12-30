// Small building blocks of the pages.
import type { ReactNode } from "react";
import { cn } from "@/lib/utils";

type PageProps = {
  title: string;
  /** What the page says at the top, if that is more than its title. */
  headline?: string;
  about?: ReactNode;
  action?: ReactNode;
  children: ReactNode;
};

export const Page = ({ title, headline, about, action, children }: PageProps) => (
  <>
    <title>{`${title} - F12`}</title>
    <div className="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h1 className="text-2xl leading-tight font-semibold tracking-[-0.02em] text-balance">{headline ?? title}</h1>
        {about && <p className="mt-0.5 max-w-prose text-muted">{about}</p>}
      </div>
      <div className="flex gap-2">{action}</div>
    </div>
    {children}
  </>
);

type CardProps = {
  title?: string;
  action?: ReactNode;
  children: ReactNode;
  className?: string;
  /** The content reaches the edges, as lists and tables do. */
  flush?: boolean;
  /** Where a link on the same page leads to. */
  id?: string;
};

export const Card = ({ title, action, children, className, flush, id }: CardProps) => (
  <section id={id} className={cn("frame", flush ? "overflow-hidden" : "p-5", className)}>
    {(title || action) && (
      <div className={cn("flex flex-wrap items-center justify-between gap-3", flush ? "border-b px-5 py-3.5" : "mb-4")}>
        <h2 className="text-[15px] font-semibold">{title}</h2>
        <div className="flex gap-2">{action}</div>
      </div>
    )}
    {children}
  </section>
);

/** An empty list says what belongs there and offers the way to add it. */
export const Empty = ({ title, children, action }: { title: string; children: ReactNode; action?: ReactNode }) => (
  <div className="frame px-6 py-14 text-center">
    <p className="text-base font-semibold">{title}</p>
    <p className="mx-auto mt-1 max-w-prose text-muted">{children}</p>
    {action && <div className="mt-4">{action}</div>}
  </div>
);

export const Table = ({ head, children }: { head: string[]; children: ReactNode }) => (
  <div className="frame overflow-hidden">
    <TableBody head={head}>{children}</TableBody>
  </div>
);

/** The table alone, for use inside a panel. */
export const TableBody = ({ head, children }: { head: string[]; children: ReactNode }) => (
  <div className="overflow-x-auto">
    <table className="w-full text-left">
      <thead className="bg-panel/50">
        <tr>
          {head.map((title) => (
            <th key={title} className="label px-4 py-3 font-medium whitespace-nowrap">
              {title}
            </th>
          ))}
        </tr>
      </thead>
      <tbody className="[&_td]:border-t [&_td]:px-4 [&_td]:py-2.5 [&_tr]:transition-colors [&_tr]:hover:bg-panel/70">
        {children}
      </tbody>
    </table>
  </div>
);

export const Loading = () => (
  <p role="status" className="text-muted">
    Loading...
  </p>
);
