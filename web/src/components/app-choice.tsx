// Which app a site is, so that the attack filter knows what is normal for it.
import { Link } from "wouter";
import { useBuiltInApps } from "@/api/apps";
import { useDraft } from "@/api/queries";
import { Field } from "./form";
import { Select } from "./ui/controls";

const other = "Choose the app if it is in the list: normal requests of these apps can look like attacks.";

export function AppChoice({ app, onChange }: { app: string; onChange: (app: string) => void }) {
  const builtIn = useBuiltInApps().data ?? [];
  const own = (useDraft().data?.apps ?? []).map((a) => a.body);
  const all = [...own, ...builtIn];
  const chosen = all.find((a) => a.id === app);
  const known = !app || chosen !== undefined;
  return (
    <Field
      label="App"
      name="wafApp"
      help={
        <>
          {chosen ? (chosen.about ?? "One of your own apps.") : other}{" "}
          <Link href="/apps" className="link">
            All apps
          </Link>
        </>
      }
    >
      {(c) => (
        <Select
          {...c}
          options={[
            ["", "Another app"],
            ...(known ? [] : [[app, app] as const]),
            ...all.map((a) => [a.id, a.name] as const),
          ]}
          value={app}
          onChange={onChange}
        />
      )}
    </Field>
  );
}
