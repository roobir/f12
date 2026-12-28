// A newer version: what it brings, how to get it, and how the last update went.
import { useState } from "react";
import { Link } from "wouter";
import { ApiError, call, sentence } from "@/api/client";
import { useAction, useEvents, useStatus } from "@/api/queries";
import type { Offer } from "@/api/types";
import { useAllowed } from "@/lib/roles";
import { when } from "@/lib/utils";
import { CopyButton } from "./copy-button";
import { Failure } from "./form";
import { ReleaseNotes } from "./release-notes";
import { State } from "./state";
import { Button } from "./ui/button";

/** Installing a version. "begun" is true from when F12 starts again; it is true too when its answer got lost by that. */
export function useInstall() {
  const alert = useStatus().data?.launcher?.alert;
  const [old, setOld] = useState<string>(); // an earlier attempt that was undone says nothing about this one
  const install = useAction((version: string) => {
    setOld(alert?.at);
    return call("POST", `update/${version}`);
  });
  const begun = install.isSuccess || (install.error instanceof ApiError && install.error.lost);
  const undone = begun && alert?.version === install.variables && alert?.at !== old ? alert : undefined;
  return { ...install, begun, undone };
}

type OfferProps = { offer: Offer; running: string; install: ReturnType<typeof useInstall> };

export function UpdateOffer({ offer, running, install }: OfferProps) {
  const admin = useAllowed("admin");
  const next = offer.install;
  const { undone } = install;
  // The version that runs in the end says how it went.
  if (install.begun) {
    if (undone)
      return (
        <State state="failed">
          F12 {undone.version} was undone, and {undone.instead} runs again. Reason: {sentence(undone.reason)}
        </State>
      );
    if (install.variables !== running)
      return <State state="draining">Starting F12 {install.variables}. Traffic keeps flowing.</State>;
    return (
      <>
        <State state="healthy">F12 {running} is running.</State>
        <Button look="go" className="mt-3" onClick={() => location.reload()}>
          Load its new pages
        </Button>
      </>
    );
  }
  return (
    <>
      {!next && !offer.image && <State state="healthy">This is the latest version.</State>}
      {next && (
        <div>
          <p className="font-medium">F12 {next} is available</p>
          {offer.security && !offer.imageSecurity && <SecurityNote />}
          {offer.changelog && <ReleaseNotes text={offer.changelog} />}
          {admin && (
            <>
              <Button look="go" className="mt-3" disabled={install.isPending} onClick={() => install.mutate(next)}>
                {install.isPending ? "Installing..." : `Install ${next}`}
              </Button>
              <p className="mt-2 text-[13px] text-muted">
                F12 copies its database first. Traffic keeps flowing, and a version that fails is undone by itself.
              </p>
            </>
          )}
        </div>
      )}
      {offer.image && (
        <div>
          <p className="font-medium">F12 {offer.image} needs a new container image</p>
          {offer.imageSecurity && <SecurityNote />}
          <p className="mt-1 text-muted">
            It has another proxy engine or filter. This interrupts traffic for a moment.
          </p>
          <ImageCommands />
        </div>
      )}
      <Failure error={install.error} />
    </>
  );
}

const SecurityNote = () => (
  <p className="mt-1">
    <State state="draining">It closes a security problem that this version has. Install it soon.</State>
  </p>
);

const commands = [
  ["Docker", "docker compose pull && docker compose up -d"],
  ["Proxmox, with the ID of the container", "f12-lxc.sh update ID"],
] as const;

/** How to update a host that cannot do it by itself. */
export const ImageCommands = () => (
  <ul className="mt-2 grid gap-2">
    {commands.map(([where, command]) => (
      <li key={where} className="flex flex-wrap items-center justify-between gap-2 rounded-md border px-3 py-2">
        <span>
          <span className="block text-[13px] text-muted">{where}</span>
          <code>{command}</code>
        </span>
        <CopyButton look="plain" text={command} label="Copy" />
      </li>
    ))}
  </ul>
);

const outcomes = ["F12_UPDATED", "F12_UPDATE_KEPT", "F12_UPDATE_UNDONE"];

export function LastUpdate() {
  const events = useEvents({ news: "true", group: "system" }).data ?? [];
  const last = events.find((e) => outcomes.includes(e.code));
  const copied = events.find((e) => e.code === "F12_UPDATE_BEGAN");
  if (!last) return null;
  return (
    <div className="mt-3 rounded-md border px-3 py-2">
      <p className="text-[13px] text-muted">Last update, {when(last.startedAt)}</p>
      <p>{last.message}</p>
      {copied && <p className="text-[13px] break-words text-muted">{copied.message}</p>}
    </div>
  );
}

/** On the dashboard, for those who can do something about it. */
export function NewVersion() {
  const status = useStatus().data;
  const operator = useAllowed("operator");
  const version = status?.offer?.install ?? status?.offer?.image;
  if (!operator || !version) return null;
  const security = status?.offer?.security;
  return (
    <div
      className={`flex flex-wrap items-center justify-between gap-3 rounded-xl px-5 py-3 ${security ? "border border-pending/30 bg-pending/10" : "border bg-card"}`}
    >
      <p>
        <strong className="font-semibold">F12 {version} is available.</strong>
        {security && " It closes a security problem that this version has."}
      </p>
      <Button asChild>
        <Link href="/system">Look at it</Link>
      </Button>
    </div>
  );
}
