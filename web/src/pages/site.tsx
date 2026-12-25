// One address for a site in both modes, so switching the view keeps your place.
import { useDraft, useMe } from "@/api/queries";
import { Loading } from "@/components/layout";
import { fromObjects } from "@/lib/quick";
import { SiteEditor } from "./site-editor";
import { QuickSiteForm } from "./site-quick";

export function SitePage({ id }: { id: string }) {
  const view = useMe().data?.view;
  const { data: draft } = useDraft();
  if (!draft) return <Loading />;
  if (view === "enterprise") return <SiteEditor id={id} />;
  if (id === "new") return <QuickSiteForm />;
  const stored = draft.sites.find((s) => s.id === id);
  const quick = stored && fromObjects(stored, draft);
  if (quick) return <QuickSiteForm existing={quick} />;
  return (
    <>
      {stored && (
        <p className="text-muted">
          This site uses settings that the Quick form does not have, so all of them are shown.
        </p>
      )}
      <SiteEditor id={id} />
    </>
  );
}
