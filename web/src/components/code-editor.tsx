// A text box for scripts, with line numbers and a mark at the line with a mistake.
import { type ComponentProps, type KeyboardEvent, useRef } from "react";
import { cn } from "@/lib/utils";

type Props = Omit<ComponentProps<"textarea">, "value" | "onChange"> & {
  value: string;
  onChange: (value: string) => void;
  wrong?: number;
};

export function CodeEditor({ value, onChange, wrong, className, ...props }: Props) {
  const numbers = useRef<HTMLDivElement>(null);
  const lines = value.split("\n").length;
  // Tab keeps moving on to the next field, as people without a mouse depend on it. A new line starts
  // below the previous one instead.
  const indent = (event: KeyboardEvent<HTMLTextAreaElement>) => {
    const box = event.currentTarget;
    const start = value.lastIndexOf("\n", box.selectionStart - 1) + 1;
    const spaces = /^ */.exec(value.slice(start, box.selectionStart))?.[0] ?? "";
    if (event.key !== "Enter" || event.nativeEvent.isComposing || spaces === "") return;
    event.preventDefault();
    box.setRangeText(`\n${spaces}`, box.selectionStart, box.selectionEnd, "end");
    onChange(box.value);
  };
  return (
    <div className="flex h-105 overflow-hidden rounded-md border border-control bg-input font-mono text-[13px] leading-5 focus-within:border-accent">
      <div ref={numbers} aria-hidden="true" className="overflow-hidden border-r bg-panel py-2 text-right text-muted">
        {Array.from({ length: lines }, (_, i) => (
          // biome-ignore lint/suspicious/noArrayIndexKey: a line number is its place
          <div key={i} className={cn("px-2.5", wrong === i + 1 && "alarm font-semibold")}>
            {i + 1}
          </div>
        ))}
        <div className="h-10" />
      </div>
      <textarea
        {...props}
        className={cn("min-w-0 flex-1 resize-none bg-transparent px-3 py-2 text-text outline-none", className)}
        wrap="off"
        spellCheck={false}
        autoCapitalize="off"
        autoCorrect="off"
        value={value}
        onKeyDown={indent}
        onChange={(e) => onChange(e.target.value)}
        onScroll={(e) => {
          if (numbers.current) numbers.current.scrollTop = e.currentTarget.scrollTop;
        }}
      />
    </div>
  );
}
