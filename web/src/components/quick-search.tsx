// Goes to any page or object by typing a part of its name. Ctrl+K or ⌘K opens it from everywhere.
import { type KeyboardEvent, useEffect, useId, useState } from "react";
import { useLocation } from "wouter";
import { useDraft, useMe } from "@/api/queries";
import { type Entry, entries, find } from "@/lib/palette";
import { pathToSupportId, readSupportId } from "@/lib/support-id";
import { cn } from "@/lib/utils";
import { Input } from "./ui/controls";
import { Dialog } from "./ui/dialog";

const mac = /Mac|iPhone|iPad/.test(navigator.userAgent);

export function QuickSearch() {
  const [open, setOpen] = useState(false);
  useEffect(() => {
    const press = (event: globalThis.KeyboardEvent) => {
      if (event.key.toLowerCase() !== "k" || !(mac ? event.metaKey : event.ctrlKey)) return;
      event.preventDefault();
      setOpen(true);
    };
    window.addEventListener("keydown", press);
    return () => window.removeEventListener("keydown", press);
  }, []);
  return (
    <>
      <button
        type="button"
        onClick={() => setOpen(true)}
        className="flex w-full items-center gap-2 rounded-md border border-control bg-input px-2.5 py-1.5 text-muted hover:text-text"
      >
        <svg viewBox="0 0 14 14" className="size-3.5" fill="none" stroke="currentColor" strokeWidth="1.5" aria-hidden>
          <circle cx="6" cy="6" r="4.25" />
          <path d="m9.2 9.2 3.3 3.3" />
        </svg>
        Search
        <kbd className="ml-auto hidden text-[12px] lg:inline">{mac ? "⌘K" : "Ctrl K"}</kbd>
      </button>
      {open && <Search onClose={() => setOpen(false)} />}
    </>
  );
}

function Search({ onClose }: { onClose: () => void }) {
  const me = useMe().data;
  const { data: draft } = useDraft();
  const [typed, setTyped] = useState("");
  const [at, setAt] = useState(0);
  const [, go] = useLocation();
  const list = useId();
  const about = "Why a visitor was kept out";
  const found: Entry[] = readSupportId(typed)
    ? [{ label: "Find this support ID", about, path: pathToSupportId(typed), words: "" }]
    : find(entries(draft, me?.view, me?.role), typed);
  const open = (entry: Entry | undefined) => {
    if (!entry) return;
    go(entry.path);
    onClose();
  };
  const press = (event: KeyboardEvent) => {
    const step = { ArrowDown: 1, ArrowUp: -1 }[event.key];
    if (step && found.length > 0) setAt((at + step + found.length) % found.length);
    else if (event.key === "Enter" && !event.nativeEvent.isComposing) open(found[at]);
    else return;
    event.preventDefault();
  };
  return (
    <Dialog open onClose={onClose} title="Go to">
      <Input
        role="combobox"
        aria-label="Search for a site, page or setting"
        aria-expanded
        aria-controls={list}
        aria-activedescendant={found[at] && `${list}-${at}`}
        placeholder="A site, page, setting or support ID"
        value={typed}
        onKeyDown={press}
        onChange={(e) => {
          setTyped(e.target.value);
          setAt(0);
        }}
      />
      <div id={list} role="listbox" aria-label="Found" className="mt-3 max-h-[50vh] overflow-y-auto">
        {found.map((entry, i) => (
          // biome-ignore lint/a11y/useKeyWithClickEvents: the keys work in the text box, which keeps the focus
          <div
            key={entry.path}
            id={`${list}-${i}`}
            role="option"
            tabIndex={-1}
            aria-selected={i === at}
            ref={i === at ? (row) => row?.scrollIntoView?.({ block: "nearest" }) : undefined}
            onClick={() => open(entry)}
            onMouseMove={() => i !== at && setAt(i)}
            className={cn("flex cursor-pointer justify-between gap-4 rounded-md px-3 py-2", i === at && "bg-panel")}
          >
            <span className="truncate font-medium">{entry.label}</span>
            <span className="truncate text-muted">{entry.about}</span>
          </div>
        ))}
      </div>
      <p role="status" className={found.length > 0 ? "sr-only" : "px-3 py-2 text-muted"}>
        {found.length > 0 ? `${found.length} found` : "Nothing has this name."}
      </p>
    </Dialog>
  );
}
