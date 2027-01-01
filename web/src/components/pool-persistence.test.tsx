import { fireEvent, render, screen } from "@testing-library/react";
import { useState } from "react";
import { expect, test } from "vitest";
import type { Pool } from "@/api/model";
import { defaults } from "@/lib/defaults";
import { PoolPersistence } from "./pool-persistence";

function Example() {
  const [pool, setPool] = useState<Pool>({ ...defaults().pools, persistence: { kind: "" } });
  return (
    <>
      <PoolPersistence pool={pool} change={(part) => setPool({ ...pool, ...part })} />
      <output>{JSON.stringify(pool.persistence)}</output>
    </>
  );
}

test("a cookie can be encrypted, and keeps its name when that changes", () => {
  render(<Example />);
  const choice = screen.getByLabelText<HTMLSelectElement>("Keep a visitor on one member by");
  const stored = () => JSON.parse(screen.getByRole("status").textContent ?? "");
  fireEvent.change(choice, { target: { value: "encrypted" } });
  expect(stored()).toEqual({ kind: "cookie", cookieName: "f12_member", encrypted: true });
  expect(choice.value).toBe("encrypted");
  fireEvent.change(screen.getByLabelText("Cookie name"), { target: { value: "mine" } });
  fireEvent.change(choice, { target: { value: "cookie" } });
  expect(stored()).toEqual({ kind: "cookie", cookieName: "mine", encrypted: false });
  fireEvent.change(choice, { target: { value: "source" } });
  expect(stored()).toEqual({ kind: "source" });
});
