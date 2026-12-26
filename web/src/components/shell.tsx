// The frame around every page: the sidebar, notices, unpublished changes, and the page itself. What is on a page asks
// how wide the page is ("@5xl:"), not the window, since the sidebar takes a part of that.
import type { ReactNode } from "react";
import { useLocation } from "wouter";
import { Crash } from "./crash";
import { DraftBar } from "./draft-bar";
import { Notices } from "./notices";
import { Sidebar } from "./sidebar";

export const Shell = ({ children }: { children: ReactNode }) => (
  <div className="min-h-screen lg:grid lg:grid-cols-[232px_minmax(0,1fr)]">
    <a href="#main" className="sr-only focus:not-sr-only focus:absolute focus:z-50 focus:bg-card focus:p-3">
      Skip to content
    </a>
    <Sidebar />
    <main
      id="main"
      tabIndex={-1}
      className="@container grid w-full grid-cols-[minmax(0,1fr)] content-start gap-4 px-4 pt-5 pb-14 outline-none sm:px-6 lg:pt-6"
    >
      <Notices />
      <DraftBar />
      <Page>{children}</Page>
    </main>
  </div>
);

/** Another address starts afresh, so a page that failed does not take the next one with it. */
function Page({ children }: { children: ReactNode }) {
  const [location] = useLocation();
  return <Crash key={location}>{children}</Crash>;
}
