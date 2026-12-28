// Letting a listed address in. It is a change to the draft like any other, and counts for all sites.
import { saveDraft, useAction, useDraft } from "@/api/queries";
import { asNetwork } from "@/lib/listed";
import { useAllowed } from "@/lib/roles";
import { Failure } from "./form";
import { Button } from "./ui/button";

export function NeverBlock({ address }: { address: string }) {
  const settings = useDraft().data?.settings[0];
  const network = asNetwork(address);
  const add = useAction(async () => {
    if (!settings?.body.crowdSec) return;
    const { crowdSec } = settings.body;
    const body = { ...settings.body, crowdSec: { ...crowdSec, neverBlock: [...crowdSec.neverBlock, network] } };
    await saveDraft({ save: [{ ...settings, body }] });
  });
  if (!useAllowed("operator") || !settings?.body.crowdSec) return null;
  const added = settings.body.crowdSec.neverBlock.includes(network);
  return (
    <div className="flex flex-wrap items-center gap-3">
      <Button onClick={() => add.mutate()} disabled={added || add.isPending}>
        {added ? "On the list Never block" : "Never block this address"}
      </Button>
      <span className="text-[13px] text-muted">Lets it in on all sites, after you publish the change.</span>
      <Failure error={add.error} />
    </div>
  );
}
