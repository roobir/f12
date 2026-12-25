// Published versions, and the way back to an earlier one.
import { useState } from "react";
import { call } from "@/api/client";
import { useAction, useSnapshots, useStatus } from "@/api/queries";
import type { Snapshot } from "@/api/types";
import { Failure } from "@/components/form";
import { Empty, Loading, Page, Table } from "@/components/layout";
import { State } from "@/components/state";
import { Button } from "@/components/ui/button";
import { Dialog } from "@/components/ui/dialog";
import { useAllowed } from "@/lib/roles";
import { when } from "@/lib/utils";

export function History() {
  const { data, error, isPending } = useSnapshots();
  const running = useStatus().data?.snapshot.seq;
  const operator = useAllowed("operator");
  const [target, setTarget] = useState<Snapshot | null>(null);
  if (isPending) return <Loading />;
  if (error) return <Failure error={error} />;
  const versions = data ?? [];
  return (
    <Page title="Versions">
      {versions.length === 0 ? (
        <Empty title="Nothing published yet">
          Every time you publish, the complete configuration is kept here, so you can go back to it.
        </Empty>
      ) : (
        <Table head={["Version", "Published", "By", "Comment", "Actions"]}>
          {versions.map((v) => (
            <tr key={v.seq}>
              <td>
                <code>{v.seq}</code>
              </td>
              <td>{when(v.createdAt)}</td>
              <td>{v.author}</td>
              <td>{v.comment}</td>
              <td>
                {v.seq === running ? (
                  <State state="healthy">Running</State>
                ) : (
                  operator && (
                    <Button look="quiet" onClick={() => setTarget(v)}>
                      Go back to this
                    </Button>
                  )
                )}
              </td>
            </tr>
          ))}
        </Table>
      )}
      {target && <Rollback target={target} onClose={() => setTarget(null)} />}
    </Page>
  );
}

function Rollback({ target, onClose }: { target: Snapshot; onClose: () => void }) {
  const rollback = useAction(() => call("POST", `snapshots/${target.seq}/rollback`));
  return (
    <Dialog
      open
      onClose={onClose}
      title={`Go back to version ${target.seq}?`}
      description="It goes live at once as a new version. Changes you have not published are replaced. Certificates are not affected."
    >
      <Failure error={rollback.error} />
      <div className="mt-4 flex gap-2">
        <Button
          look="go"
          disabled={rollback.isPending}
          onClick={() => rollback.mutate(undefined, { onSuccess: onClose })}
        >
          {rollback.isPending ? "Going back..." : `Go back to version ${target.seq}`}
        </Button>
        <Button onClick={onClose}>Cancel</Button>
      </div>
    </Dialog>
  );
}
