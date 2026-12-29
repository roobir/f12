// Filter profiles: how strict the attack filter is. The list and the editor.
import type { WAFProfile } from "@/api/model";
import { EditorPage } from "@/components/editor";
import { Field } from "@/components/form";
import { Card } from "@/components/layout";
import { ObjectList } from "@/components/object-list";
import { Input, Select, Switch } from "@/components/ui/controls";
import { type Editor, useEditor } from "@/lib/editor";

const levels = [
  ["1", "1: for most sites, few false alarms"],
  ["2", "2: for sites with personal data"],
  ["3", "3: strict, needs exceptions"],
  ["4", "4: strictest, needs many exceptions"],
] as const;

const decode = [
  ["", "Report"],
  ["block", "Count like any other"],
  ["off", "Do not look"],
] as const;

export const WAFProfiles = () => (
  <ObjectList
    kind="waf"
    title="Filter profiles"
    what="filter profile"
    about="A profile sets how strict the attack filter is. Sites without one use level 1, which suits most of them."
    head={["Level", "Reads of a body", "Used by"]}
    cells={(p, draft) => [
      p.paranoia,
      `${p.bodyKb} KB, larger ones are ${p.rejectLarger ? "refused" : "let through"}`,
      draft.sites
        .filter((s) => s.body.waf.profileId === p.id)
        .map((s) => s.body.name)
        .join(", ") || <span className="text-muted">Nothing</span>,
    ]}
  />
);

export function WAFEditor({ id }: { id: string }) {
  const editor = useEditor("waf", id, "/waf");
  const users = editor && editor !== "missing" ? editor.draft.sites.filter((s) => s.body.waf.profileId === id) : [];
  return (
    <EditorPage what="filter profile" home="/waf" editor={editor} usedBy={users.map((s) => s.body.name)}>
      {(ready) => <WAFFields {...ready} />}
    </EditorPage>
  );
}

export function WAFFields({ body: p, change }: Pick<Editor<"waf">, "body" | "change">) {
  const number = (key: "threshold" | "bodyKb", max: number) => ({
    type: "number",
    min: 1,
    max,
    value: p[key],
    onChange: (e: { target: { value: string } }) => change({ [key]: Number(e.target.value) }),
  });
  return (
    <Card>
      <div className="grid gap-5 sm:grid-cols-2">
        <Field label="Name" name="name">
          {(c) => <Input {...c} value={p.name} onChange={(e) => change({ name: e.target.value })} required />}
        </Field>
        <Field label="Level" name="paranoia" help="Called paranoia level in the OWASP Core Rule Set.">
          {(c) => (
            <Select
              {...c}
              options={levels}
              value={String(p.paranoia)}
              onChange={(level) => change({ paranoia: Number(level) })}
            />
          )}
        </Field>
        <Field
          label="Block from a score of"
          name="threshold"
          help="Every rule that matches adds to the score, a critical one adds 5. A higher number blocks less."
        >
          {(c) => <Input {...c} {...number("threshold", 1000)} />}
        </Field>
        <Field
          label="Read of each body (KB)"
          name="bodyKb"
          help="Up to 512. More takes more time: about 25 ms of processor time for 128 KB of text."
        >
          {(c) => <Input {...c} {...number("bodyKb", 512)} />}
        </Field>
        <Field
          label="Attacks written in base64"
          name="decode"
          help="F12 looks into values that are readable text in base64. Let it report for some days before they count."
        >
          {(c) => (
            <Select
              {...c}
              options={decode}
              value={p.decode ?? ""}
              onChange={(value) => change({ decode: (value || undefined) as WAFProfile["decode"] })}
            />
          )}
        </Field>
      </div>
      <div className="mt-4">
        <Switch
          id="reject"
          label="Refuse larger bodies"
          checked={p.rejectLarger}
          onChange={(rejectLarger) => change({ rejectLarger })}
        >
          When off, the filter does not see what comes after this size, and large uploads work. When on, they fail.
          Bodies sent as an image, video or archive are never read, whatever their size.
        </Switch>
      </div>
    </Card>
  );
}
