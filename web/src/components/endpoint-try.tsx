// Says which endpoint would take a request, also before the list is saved.
import { useState } from "react";
import { call } from "@/api/client";
import type { EndpointList } from "@/api/endpoints";
import { useAction } from "@/api/queries";
import { commonMethods } from "@/lib/endpoints";
import { Failure } from "./form";
import { Card } from "./layout";
import { Button } from "./ui/button";
import { Input, Select } from "./ui/controls";

export function EndpointTry({ list }: { list: EndpointList }) {
  const [method, setMethod] = useState("GET");
  const [path, setPath] = useState("");
  const ask = useAction(async () => {
    const { endpoint } = await call<{ endpoint: number }>("POST", "endpoints/try", { list, method, path });
    return { asked: `${method} ${path}`, found: list.endpoints[endpoint] };
  });
  if (list.endpoints.length === 0) return null;
  const answer = ask.data;
  return (
    <Card title="Try an address">
      <div className="flex flex-wrap items-center gap-2">
        <Select
          aria-label="Method to try"
          className="w-auto"
          options={commonMethods.map((m) => [m, m] as const)}
          value={method}
          onChange={setMethod}
        />
        <Input
          aria-label="Path to try"
          mono
          className="max-w-md"
          placeholder="/users/12"
          value={path}
          onChange={(e) => setPath(e.target.value)}
        />
        <Button disabled={!path.startsWith("/") || ask.isPending} onClick={() => ask.mutate()}>
          Try
        </Button>
      </div>
      <Failure error={ask.error} />
      {answer && (
        <p role="status" className="mt-3">
          {answer.found ? (
            <>
              <code>{answer.asked}</code> belongs to{" "}
              <code>
                {answer.found.methods.join(" ")} {answer.found.path}
              </code>
              . Its parameters and content still have to fit.
            </>
          ) : (
            <>
              No endpoint takes <code>{answer.asked}</code>, so a site that blocks would refuse it.
            </>
          )}
        </p>
      )}
    </Card>
  );
}
