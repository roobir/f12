// Sign-in providers: where visitors of the sites sign in. The list and the editor.
import { useState } from "react";
import { setClientSecret } from "@/api/identity";
import { useClientSecrets } from "@/api/queries";
import { EditorPage } from "@/components/editor";
import { IdentityFields } from "@/components/identity-fields";
import { ObjectList } from "@/components/object-list";
import { useEditor } from "@/lib/editor";
import { useAllowed } from "@/lib/roles";
import { sitesOf } from "@/lib/visitors";

export function IdentityProviders() {
  const secrets = useClientSecrets(useAllowed("operator")).data;
  return (
    <ObjectList
      kind="identity"
      title="Sign-in providers"
      what="sign-in provider"
      about="Visitors can sign in before they reach an app, with any provider that speaks OpenID Connect, such as Radish, Keycloak or Entra ID."
      head={["Address", "Client secret", "Used by"]}
      cells={(p, draft) => [
        p.issuer,
        secrets && (secrets.some((s) => s.provider === p.id && s.tokenUrl === p.tokenUrl) ? "Stored" : "Missing"),
        sitesOf(p.id, draft.sites)
          .map((s) => s.name)
          .join(", ") || <span className="text-muted">Nothing</span>,
      ]}
    />
  );
}

export function IdentityEditor({ id }: { id: string }) {
  const [secret, setSecret] = useState("");
  const editor = useEditor("identity", id, "/identity", {
    after: async (provider) => secret && setClientSecret(provider, secret),
  });
  const users = editor && editor !== "missing" ? sitesOf(id, editor.draft.sites) : [];
  return (
    <EditorPage what="sign-in provider" home="/identity" editor={editor} usedBy={users.map((s) => s.name)}>
      {(ready) => <IdentityFields editor={ready} sites={users} secret={secret} onSecret={setSecret} />}
    </EditorPage>
  );
}
