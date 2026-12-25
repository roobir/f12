// The card for one's own one-time codes: turning them on and off, and new recovery codes.
import { type ReactNode, useState } from "react";
import { call } from "@/api/client";
import { useAction, useSecondFactor } from "@/api/queries";
import type { SecondFactor as Factor, RecoveryCodes } from "@/api/types";
import { CodeInput } from "./code-input";
import { Failure, Form } from "./form";
import { Card, Loading } from "./layout";
import { PasswordField } from "./password-field";
import { QrCode } from "./qr-code";
import { RecoveryList } from "./recovery-list";
import { State } from "./state";
import { Button } from "./ui/button";
import { Dialog } from "./ui/dialog";

type Open = "setup" | "off" | "recovery" | null;
const titles = { setup: "Turn on one-time codes", off: "Turn off one-time codes", recovery: "New recovery codes" };

export function SecondFactor() {
  const { data: factor, error } = useSecondFactor();
  const [open, setOpen] = useState<Open>(null);
  const [setup, setSetup] = useState<Factor | null>(null);
  const [codes, setCodes] = useState<string[] | null>(null);
  if (!factor) return error ? <Failure error={error} /> : <Loading />;
  const close = () => {
    setOpen(null);
    setSetup(null);
    setCodes(null);
  };
  return (
    <Card title="One-time codes">
      <State state={factor.on ? "healthy" : "unknown"}>{factor.on ? "On" : "Off"}</State>
      <p className="mt-2 mb-4 max-w-prose text-muted">
        {factor.on
          ? `Signing in takes your password and a code from your app. You have ${factor.recoveryLeft} unused recovery ${factor.recoveryLeft === 1 ? "code" : "codes"}.`
          : "With these, a stolen password is not enough to sign in: F12 also asks for a code from an app on your phone. Turn them on before F12 can be reached from the internet."}
      </p>
      <div className="flex flex-wrap gap-2">
        {factor.on ? (
          <>
            <Button onClick={() => setOpen("recovery")}>Make new recovery codes</Button>
            <Button onClick={() => setOpen("off")}>Turn off</Button>
          </>
        ) : (
          <Button
            look="go"
            onClick={() => {
              setSetup(factor); // stays the same while reading again brings a new secret
              setOpen("setup");
            }}
          >
            Turn on
          </Button>
        )}
      </div>
      <Dialog open={open !== null} onClose={close} title={codes ? "Save your recovery codes" : titles[open ?? "setup"]}>
        {codes ? (
          <RecoveryList codes={codes} onDone={close} />
        ) : open === "setup" && setup ? (
          <SetUp factor={setup} onDone={setCodes} />
        ) : open === "off" ? (
          <Confirm path="off" action="Turn off" onDone={close} />
        ) : (
          <Confirm path="recovery" action="Make new codes" onDone={(made) => setCodes(made?.recovery ?? null)}>
            <p>The old recovery codes stop working.</p>
          </Confirm>
        )}
      </Dialog>
    </Card>
  );
}

function SetUp({ factor, onDone }: { factor: Factor; onDone: (codes: string[]) => void }) {
  const [password, setPassword] = useState("");
  const [code, setCode] = useState("");
  const turnOn = useAction(() =>
    call<RecoveryCodes>("POST", "me/second-factor", { password, secret: factor.secret, code }),
  );
  return (
    <Form
      onSubmit={() => turnOn.mutate(undefined, { onSuccess: (made) => onDone(made.recovery) })}
      error={turnOn.error}
    >
      <p>Scan this with an authenticator app, such as the one in your password manager.</p>
      <div className="flex flex-wrap items-center gap-5">
        <QrCode text={factor.address ?? ""} label="QR code for your authenticator app" />
        <div className="min-w-48 flex-1">
          <p className="text-muted">No camera? Enter this key in the app:</p>
          <code className="mt-1 block break-all select-all">{factor.secret?.match(/.{4}/g)?.join(" ")}</code>
        </div>
      </div>
      <CodeInput value={code} onChange={setCode} recovery={false} />
      <PasswordField value={password} onChange={setPassword} />
      <div>
        <Button type="submit" look="go" disabled={turnOn.isPending || !password || !code}>
          Turn on
        </Button>
      </div>
    </Form>
  );
}

type ConfirmProps = {
  path: string;
  action: string;
  onDone: (made?: RecoveryCodes) => void;
  children?: ReactNode;
};

/** Asks for the password and a code before an action that weakens or replaces something. */
function Confirm({ path, action, onDone, children }: ConfirmProps) {
  const [password, setPassword] = useState("");
  const [code, setCode] = useState("");
  const act = useAction(() => call<RecoveryCodes | undefined>("POST", `me/second-factor/${path}`, { password, code }));
  return (
    <Form onSubmit={() => act.mutate(undefined, { onSuccess: onDone })} error={act.error}>
      {children}
      <PasswordField value={password} onChange={setPassword} />
      <CodeInput value={code} onChange={setCode} />
      <div>
        <Button type="submit" look="go" disabled={act.isPending || !password || !code}>
          {action}
        </Button>
      </div>
    </Form>
  );
}
