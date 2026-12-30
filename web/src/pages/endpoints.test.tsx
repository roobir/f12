// Lists of endpoints: copying, importing, editing, trying, and choosing one for a site.
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import type { EndpointList } from "@/api/endpoints";
import type { Stored } from "@/api/model";
import { create } from "@/lib/defaults";
import { open, type Sent } from "@/test-api";

const user = userEvent.setup({ delay: null });
const known: EndpointList = { id: "git", name: "Git", endpoints: [{ path: "/*", methods: ["GET"], learning: true }] };
const list = create("endpoints", {
  name: "Shop",
  endpoints: [
    { path: "/users/{id}", methods: ["GET"], learning: true },
    { path: "/users", methods: ["POST"], body: { types: ["application/json"], schema: "user" } },
  ],
  schemas: { user: { type: "object" }, old: {} },
});
const site = create("sites", { name: "shop", waf: { mode: "block", endpointsId: list.id, endpoints: "watch" } });
const answers = {
  "GET endpoints/known": { body: [known] },
  "GET draft": {
    body: [
      { ...list, version: 1 },
      { ...site, version: 1 },
    ],
  },
  "PUT draft": {},
};
const saved = async (sent: Sent[]) => {
  await waitFor(() => expect(sent.some((s) => s.request === "PUT draft")).toBe(true));
  return (sent.find((s) => s.request === "PUT draft") as { body: Stored<"endpoints">[] }).body[0]?.body as EndpointList;
};

test("a ready-made list can be copied, and says who uses the own ones", async () => {
  const sent = open("/endpoints", answers);
  expect(await screen.findByText("2 endpoints, 1 still learning. Used by shop")).toBeTruthy();
  await user.click(await screen.findByRole("button", { name: "Copy Git" }));
  const copy = await saved(sent);
  expect(copy).toMatchObject({ name: "Git", endpoints: known.endpoints });
  expect(copy.id).not.toBe("git");
});

test("an OpenAPI file is read first, and added only then", async () => {
  const sent = open("/endpoints", {
    ...answers,
    "POST endpoints/import": {
      body: { list: { ...known, id: "", name: "Pets" }, notes: ["/pets: XML is not checked"] },
    },
  });
  await user.click(await screen.findByRole("button", { name: "Import OpenAPI" }));
  await user.upload(await screen.findByLabelText("File"), new File(["openapi: 3.1.0"], "pets.yaml"));
  await user.click(screen.getByRole("button", { name: "Read" }));
  expect(await screen.findByText("/pets: XML is not checked")).toBeTruthy();
  expect(sent).toEqual([{ request: "POST endpoints/import", body: { data: btoa("openapi: 3.1.0") } }]);
  await user.click(screen.getByRole("button", { name: "Add to the draft" }));
  expect(await saved(sent)).toMatchObject({ name: "Pets", endpoints: known.endpoints });
});

test("a description can be pasted, and compared with a list that is there", async () => {
  const found = {
    id: "",
    name: "Shop 2",
    endpoints: [
      { path: "/users/{user}", methods: ["GET"], parameters: [{ name: "full", in: "query", type: "boolean" }] },
      { path: "/orders", methods: ["GET"] },
    ],
  };
  const sent = open(`/endpoints/${list.id}`, {
    ...answers,
    "POST endpoints/import": { body: { list: found, notes: [] } },
  });
  await user.click(await screen.findByRole("button", { name: "Compare with OpenAPI" }));
  await user.type(await screen.findByLabelText("Or paste it"), "openapi: 3.1.0");
  await user.click(screen.getByRole("button", { name: "Read" }));
  expect(await screen.findByLabelText("New: 1")).toHaveProperty("checked", true);
  expect(sent[0]?.body).toEqual({ data: btoa("openapi: 3.1.0") });
  expect(screen.getByLabelText("Changed: 1")).toHaveProperty("checked", false);
  expect(screen.getByText("adds full")).toBeTruthy();
  await user.click(screen.getByLabelText("Not in the description: 1"));
  await user.click(screen.getByRole("button", { name: "Take over 2 endpoints" }));
  await user.click(screen.getByRole("button", { name: /^Save/ }));
  const next = await saved(sent);
  expect(next.endpoints.map((e) => e.path)).toEqual(["/users/{id}", "/orders"]);
});

test("several endpoints are changed at once, and what was removed comes back", async () => {
  const paths = ["/b", "/a", "/c"];
  const body = { ...list.body, endpoints: paths.map((path) => ({ path, methods: ["GET"], learning: true })) };
  const sent = open(`/endpoints/${list.id}`, { ...answers, "GET draft": { body: [{ ...list, body, version: 1 }] } });
  await user.selectOptions(await screen.findByLabelText("Order"), "By path");
  const rows = () => screen.queryAllByRole("button", { expanded: false, name: /^GET/ }).map((b) => b.textContent);
  expect(rows().map((r) => r?.slice(0, 6))).toEqual(["GET /a", "GET /b", "GET /c"]);
  await user.click(screen.getByLabelText("Select GET /a"));
  await user.click(screen.getByLabelText("Select GET /b"));
  await user.click(screen.getByRole("button", { name: "Put in force" }));
  await user.click(screen.getByRole("button", { name: "Remove" }));
  expect(rows().length).toBe(1);
  await user.click(screen.getByRole("button", { name: "Undo" }));
  await user.selectOptions(screen.getByLabelText("Show"), "In force");
  expect(rows().length).toBe(2);
  await user.selectOptions(screen.getByLabelText("Show"), "All");
  await user.click(screen.getByRole("button", { name: "Duplicate GET /c" }));
  await user.clear(screen.getByLabelText("Path"));
  await user.type(screen.getByLabelText("Path"), "/0");
  await user.click(screen.getByRole("switch", { name: /tracking parameters/ }));
  await user.click(screen.getByRole("button", { name: /^Save/ }));
  const next = await saved(sent);
  expect(next.endpoints.map((e) => [e.path, e.learning ?? false])).toEqual([
    ["/b", false],
    ["/a", false],
    ["/c", true],
    ["/0", true],
  ]);
  expect(next.tracking).toBeUndefined(); // new lists have it on
});

test("an endpoint is changed with its parameters, and schemas that nobody uses are dropped", async () => {
  const sent = open(`/endpoints/${list.id}`, answers);
  await user.click(await screen.findByRole("button", { name: /GET \/users\/\{id\}/, expanded: false }));
  await user.click(screen.getByLabelText("DELETE"));
  await user.click(screen.getByRole("switch", { name: /^Learning/ }));
  await user.click(screen.getByRole("button", { name: "Add parameter" }));
  const all = screen.getAllByLabelText("Name");
  await user.type(all.at(-1) as HTMLElement, "id");
  await user.selectOptions(screen.getByLabelText("Where"), "Path");
  await user.selectOptions(screen.getByLabelText("Type"), "Whole number");
  await user.click(screen.getByRole("button", { name: /^Save/ }));
  const next = await saved(sent);
  expect(next.endpoints[0]).toEqual({
    path: "/users/{id}",
    methods: ["GET", "DELETE"],
    parameters: [{ name: "id", in: "path", type: "whole" }],
  });
  expect(Object.keys(next.schemas ?? {})).toEqual(["user"]);
});

test("a new endpoint has nothing of the one that was open", async () => {
  const strict = {
    ...list,
    body: { ...list.body, endpoints: [{ path: "/a", methods: ["GET", "REPORT"], rulesOff: [942100] }] },
  };
  const sent = open(`/endpoints/${list.id}`, { ...answers, "GET draft": { body: [{ ...strict, version: 1 }] } });
  await user.click(await screen.findByRole("button", { name: /GET REPORT \/a/, expanded: false }));
  expect(screen.getByLabelText<HTMLTextAreaElement>("Rules that are off here").value).toBe("942100");
  await user.click(screen.getByRole("button", { name: "Add endpoint" }));
  expect(screen.getByLabelText<HTMLInputElement>("Other methods").value).toBe("");
  await user.type(screen.getByLabelText("Rules that are off here"), "941100");
  await user.click(screen.getByRole("button", { name: /^Save/ }));
  expect((await saved(sent)).endpoints.map((e) => e.rulesOff)).toEqual([[941100], [942100]]);
});

test("a parameter that is removed takes its values with it", async () => {
  const parameters = ["a", "b"].map((name) => ({ name, in: "query" as const, type: "text", values: [`${name}1`] }));
  const body = { ...list.body, endpoints: [{ path: "/a", methods: ["GET"], parameters }] };
  open(`/endpoints/${list.id}`, { ...answers, "GET draft": { body: [{ ...list, body, version: 1 }] } });
  await user.click(await screen.findByRole("button", { name: /GET \/a/, expanded: false }));
  for (const name of [/^a Address/, "Remove a", /^b Address/]) await user.click(screen.getByRole("button", { name }));
  expect(screen.getByLabelText<HTMLTextAreaElement>("Only these values").value).toBe("b1");
});

test("a schema keeps its endpoints when its name changes, and has to be JSON", async () => {
  const sent = open(`/endpoints/${list.id}`, answers);
  await user.click(await screen.findByRole("button", { name: "Open the schema user" }));
  const dialog = within(await screen.findByRole("dialog"));
  await user.clear(dialog.getByLabelText("Name"));
  await user.type(dialog.getByLabelText("Name"), "person");
  await user.clear(dialog.getByLabelText("Schema"));
  await user.type(dialog.getByLabelText("Schema"), "nonsense");
  await user.click(dialog.getByRole("button", { name: "Keep schema" }));
  expect(dialog.getByText(/This is not JSON/)).toBeTruthy();
  await user.clear(dialog.getByLabelText("Schema"));
  await user.type(dialog.getByLabelText("Schema"), "true");
  await user.click(dialog.getByRole("button", { name: "Keep schema" }));
  await user.click(screen.getByRole("button", { name: /^Save/ }));
  const next = await saved(sent);
  expect(next.schemas).toEqual({ person: true });
  expect(next.endpoints[1]?.body?.schema).toBe("person");
});

test("an address can be tried before anything is saved", async () => {
  const sent = open(`/endpoints/${list.id}`, { ...answers, "POST endpoints/try": { body: { endpoint: -1 } } });
  await user.type(await screen.findByLabelText("Path to try"), "/admin");
  await user.click(screen.getByRole("button", { name: "Try" }));
  expect(await screen.findByText(/so a site that blocks would refuse it/)).toBeTruthy();
  expect(sent[0]?.body).toMatchObject({ method: "GET", path: "/admin", list: { name: "Shop" } });
});

test("a site gets a list that reports at first, and learns only from networks at home", async () => {
  const plain = create("sites", { name: "shop", waf: { mode: "learn" } });
  const sent = open(`/sites/${plain.id}`, {
    ...answers,
    "GET draft": {
      body: [
        { ...list, version: 1 },
        { ...plain, version: 1 },
      ],
    },
  });
  await user.selectOptions(await screen.findByLabelText("List"), "Shop");
  await user.click(screen.getByRole("switch", { name: /Suggest endpoints/ }));
  await user.click(screen.getByRole("button", { name: /^Save/ }));
  const body = (await saved(sent)) as unknown as { waf: object };
  expect(body.waf).toMatchObject({ mode: "learn", endpointsId: list.id, endpoints: "watch" });
  expect((body.waf as { recordFrom: string[] }).recordFrom).toContain("192.168.0.0/16");
});
