import { fireEvent, render, screen } from "@testing-library/react";
import { useState } from "react";
import { expect, test } from "vitest";
import type { Limit } from "@/api/model";
import { LimitField } from "./limit-field";

function Example({ start }: { start?: Limit }) {
  const [limit, setLimit] = useState(start);
  return (
    <>
      <LimitField limit={limit} help="" onChange={setLimit} />
      <output>{JSON.stringify(limit ?? "none")}</output>
    </>
  );
}

test("a number sets a limit and an empty field removes it", () => {
  render(<Example />);
  const requests = screen.getByLabelText("Requests per visitor");
  const time = screen.getByLabelText<HTMLSelectElement>("Time of the limit");
  expect(time.disabled).toBe(true);
  fireEvent.change(requests, { target: { value: "100" } });
  fireEvent.change(time, { target: { value: "10" } });
  expect(screen.getByRole("status").textContent).toBe('{"requests":100,"seconds":10}');
  fireEvent.change(requests, { target: { value: "" } });
  expect(screen.getByRole("status").textContent).toBe('"none"');
});

test("a time that was set through the API stays", () => {
  render(<Example start={{ requests: 5, seconds: 900 }} />);
  expect(screen.getByLabelText<HTMLSelectElement>("Time of the limit").value).toBe("900");
});
