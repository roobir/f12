// The colours of the interface, each with a small picture of what it looks like.
import { useState } from "react";
import { Page } from "@/components/layout";
import { State } from "@/components/state";
import { chooseTheme, currentTheme, themes } from "@/lib/theme";

export function Appearance() {
  const [chosen, setChosen] = useState(currentTheme);
  return (
    <Page
      title="Appearance"
      about="Only for you, in this browser. So a screen on the wall can look different from your laptop."
    >
      <fieldset>
        <legend className="sr-only">Colours</legend>
        <div className="grid gap-4 @lg:grid-cols-2 @4xl:grid-cols-3">
          {themes.map(([id, name]) => (
            <label
              key={id}
              className="frame cursor-pointer overflow-hidden has-checked:outline-2 has-checked:outline-traffic has-focus-visible:outline-2 has-focus-visible:outline-text"
            >
              <Sample theme={id} />
              <span className="flex items-center gap-2.5 border-t px-4 py-3 font-medium">
                <input
                  type="radio"
                  name="theme"
                  aria-label={name}
                  className="accent-accent"
                  checked={id === chosen}
                  onChange={() => {
                    chooseTheme(id);
                    setChosen(id);
                  }}
                />
                {name}
                {id === "dark" && <span className="font-normal text-muted">Default</span>}
              </span>
            </label>
          ))}
        </div>
      </fieldset>
    </Page>
  );
}

const line = "M0 26 12 20 24 23 36 11 48 16 60 7 72 13 84 4 96 10";

/** A dashboard in small. It is drawn with the colours of the theme that it shows. */
const Sample = ({ theme }: { theme: string }) => (
  <span data-theme={theme} aria-hidden="true" className="grid grid-cols-[3rem_1fr] bg-canvas text-text">
    <span className="grid content-start gap-1.5 border-r bg-card p-2">
      <span className="h-2 rounded-full bg-traffic" />
      <span className="h-2 rounded-full bg-control/60" />
      <span className="h-2 rounded-full bg-control/60" />
    </span>
    <span className="grid gap-2 p-3">
      <span className="rounded-md border border-ok/25 bg-ok/10 px-2.5 py-1.5 text-xs font-medium">All is well</span>
      <span className="flex items-end justify-between gap-3 rounded-md border bg-card px-2.5 py-2">
        <span className="grid gap-1 text-xs">
          <State state="healthy">Healthy</State>
          <State state="draining">Waiting</State>
          <State state="failed">Down</State>
        </span>
        <svg
          aria-hidden="true"
          viewBox="0 0 96 30"
          className="h-9 w-24 text-traffic"
          fill="none"
          stroke="currentColor"
          strokeWidth="2"
        >
          <path d={line} />
        </svg>
      </span>
    </span>
  </span>
);
