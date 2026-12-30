// One endpoint of a list, with its settings below when it is open.
import type { Endpoint } from "@/api/endpoints";
import { summary } from "@/lib/endpoints";
import { EndpointFields } from "./endpoint-fields";
import { State } from "./state";
import { Button } from "./ui/button";

type Props = {
  id: string;
  endpoint: Endpoint;
  schemas: string[];
  open: boolean;
  chosen: boolean;
  onOpen: () => void;
  onChoose: (on: boolean) => void;
  change: (more: Partial<Endpoint>) => void;
  onDuplicate: () => void;
  onRemove: () => void;
};

export function EndpointRow({ id, endpoint: e, schemas, open, chosen, ...on }: Props) {
  const name = `${e.methods.join(" ")} ${e.path}`;
  return (
    <li className="rounded-lg border">
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1 px-3 py-2">
        <input
          type="checkbox"
          aria-label={`Select ${name}`}
          checked={chosen}
          onChange={(x) => on.onChoose(x.target.checked)}
        />
        <button
          type="button"
          aria-expanded={open}
          onClick={on.onOpen}
          className="mr-auto min-w-0 flex-1 basis-60 text-left"
        >
          <span className="font-mono text-[13px] break-all">
            <span className="text-muted">{e.methods.join(" ") || "No method"}</span> {e.path}
          </span>
          <span className="block text-[13px] break-words text-muted">{e.about || summary(e)}</span>
        </button>
        <State state={e.learning ? "unknown" : "healthy"}>{e.learning ? "Learning" : "In force"}</State>
        <Button look="quiet" aria-label={`Duplicate ${name}`} onClick={on.onDuplicate}>
          Duplicate
        </Button>
        <Button look="quiet" aria-label={`Remove ${name}`} onClick={on.onRemove}>
          Remove
        </Button>
      </div>
      {open && (
        <div className="border-t p-4">
          <EndpointFields id={id} endpoint={e} schemas={schemas} change={on.change} />
        </div>
      )}
    </li>
  );
}
