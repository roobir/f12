// Shows what a host rewrite does, with the names being typed.
import type { Rewrite } from "@/api/model";
import { advice, type Example, example } from "@/lib/rewrite";
import { State } from "./state";

type Props = { rewrite: Rewrite; hosts?: string[] };

export function RewritePreview({ rewrite, hosts }: Props) {
  const found = example(rewrite, hosts);
  const problem = advice(rewrite);
  return (
    <div className="rounded-md bg-input p-4" aria-live="polite">
      <h3 className="label mb-3">What happens</h3>
      {problem && (
        <p className="mb-3">
          <State state="draining">{problem}</State>
        </p>
      )}
      {found ? (
        <Steps {...found} rewrite={rewrite} />
      ) : (
        !problem && <p className="text-muted">Fill in both names to see what changes on the way.</p>
      )}
    </div>
  );
}

const Steps = ({ visitor, app, rewrite: r }: Example & { rewrite: Rewrite }) => (
  <ol className="grid gap-3">
    <Step title="The visitor opens" from={`https://${visitor}/`} />
    <Step title="The app is asked for" from={`Host: ${visitor}`} to={`Host: ${app}`} on />
    <Step
      title="Origin and Referer"
      from={`Origin: https://${visitor}`}
      to={`Origin: https://${app}`}
      on={r.origin}
      off="The app sees the visitor's name here and may refuse forms and sign-ins."
    />
    <Step
      title="The app redirects"
      from={`Location: https://${app}/login`}
      to={`Location: https://${visitor}/login`}
      on={r.location}
      off="The visitor is sent to a name that may not work from outside."
    />
    <Step
      title="The app sets a cookie"
      from={`Domain=${app}`}
      to={`Domain=${visitor}`}
      on={r.cookies}
      off="Browsers refuse a cookie for another name, so signing in can fail."
    />
  </ol>
);

type StepProps = { title: string; from: string; to?: string; on?: boolean; off?: string };

const Step = ({ title, from, to, on, off }: StepProps) => (
  <li className="grid gap-x-4 gap-y-0.5 sm:grid-cols-[11rem_minmax(0,1fr)]">
    <span className="text-muted">{title}</span>
    <span className="min-w-0">
      <code className={to && on ? "break-all text-muted line-through decoration-control" : "break-all"}>{from}</code>
      {to && on && (
        <>
          <span className="sr-only"> becomes </span>
          <code className="block break-all">{to}</code>
        </>
      )}
      {to && !on && <span className="block text-[13px] text-pending">Not changed. {off}</span>}
    </span>
  </li>
);
