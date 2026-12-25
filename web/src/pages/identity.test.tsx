import { fireEvent, screen, waitFor } from "@testing-library/react";
import { expect, test } from "vitest";
import { create } from "@/lib/defaults";
import { open } from "@/test-api";

const found = {
  issuer: "https://id.test",
  authorizationUrl: "https://id.test/a",
  tokenUrl: "https://id.test/t",
  keysUrl: "https://id.test/k",
  logoutUrl: "",
  basicAuth: false,
  scopes: ["groups"],
};
const provider = { ...create("identity", { ...found, name: "Radish", clientId: "f12" }), version: 3 };

const type = (label: string, value: string) => fireEvent.change(screen.getByLabelText(label), { target: { value } });

test("a provider is looked up, saved, and gets its secret apart from the draft", async () => {
  const sent = open("/identity/new", {
    "POST identity/lookup": { body: found },
    "GET identity/secrets": { body: [] },
    "PUT draft": { body: [] },
    "PUT identity/secrets": {},
  });
  await screen.findByLabelText("Address");
  type("Name", "Radish");
  type("Address", "https://id.test");
  fireEvent.click(screen.getByRole("button", { name: "Look up" }));
  await screen.findByText("Found");
  expect(screen.getByLabelText<HTMLInputElement>("Token address").value).toBe("https://id.test/t");
  type("Client ID", "f12");
  type("Client secret", "cl13nt");
  fireEvent.click(screen.getByRole("button", { name: "Add sign-in provider" }));
  await waitFor(() => expect(sent.map((s) => s.request)).toContain("PUT identity/secrets"));
  const [draft, secret] = sent.slice(-2);
  expect(JSON.stringify(draft?.body)).not.toContain("cl13nt");
  const id = (draft?.body as { id: string }[] | undefined)?.[0]?.id;
  expect(id).toBeTruthy();
  expect(secret?.body).toEqual({ provider: id, tokenUrl: "https://id.test/t", secret: "cl13nt" });
});

test("a stored secret is kept, and the return address of each site is shown", async () => {
  const site = create("sites", { name: "git", hostnames: ["git.test"], signIn: { providerId: provider.id } });
  const sent = open(`/identity/${provider.id}`, {
    "GET draft": { body: [provider, { ...site, version: 1 }] },
    "GET identity/secrets": { body: [{ provider: provider.id, tokenUrl: found.tokenUrl }] },
    "PUT draft": { body: [] },
  });
  await screen.findByText("Stored. Leave empty to keep it.");
  screen.getByText("https://git.test/.f12/callback");
  screen.getByText("In use by git");
  fireEvent.click(screen.getByRole("button", { name: "Save changes" }));
  await waitFor(() => expect(sent.map((s) => s.request)).toEqual(["PUT draft"]));
});
