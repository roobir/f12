// A text box for lists with one entry per line.
import { type ComponentProps, useState } from "react";
import { words } from "@/lib/hosts";
import { Textarea } from "./ui/controls";

type Props = Omit<ComponentProps<"textarea">, "value" | "onChange"> & {
  value: string[];
  onChange: (value: string[]) => void;
  /** Splits the text; the default also splits at spaces and commas. */
  read?: (text: string) => string[];
};

/** A list with one entry per line. It keeps the text as typed, or a new line would vanish at once. */
export function ListInput({ value, onChange, read = words, ...props }: Props) {
  const [text, setText] = useState(value.join("\n"));
  const change = (next: string) => {
    setText(next);
    onChange(read(next));
  };
  return <Textarea mono rows={3} value={text} onChange={(e) => change(e.target.value)} {...props} />;
}
