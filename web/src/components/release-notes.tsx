// What a version brings, from its signed notes. They are Markdown, of which only headings, lists, bold and code are used.
import type { ReactNode } from "react";

type Block = { kind: "heading" | "item" | "text"; text: string };

/** Lines of one paragraph or item belong together, as in Markdown. */
export function blocksOf(notes: string): Block[] {
  const blocks: Block[] = [];
  let open = false;
  for (const line of notes.split("\n")) {
    const [, mark, text = ""] = /^(#+ |- )?(.*)$/.exec(line.trimEnd()) ?? [];
    if (mark) blocks.push({ kind: mark === "- " ? "item" : "heading", text });
    else if (open && text) blocks[blocks.length - 1] = join(blocks.at(-1), text);
    else if (text) blocks.push({ kind: "text", text });
    open = text !== "" && !mark?.startsWith("#");
  }
  return blocks;
}

const join = (block: Block | undefined, text: string): Block => ({
  kind: block?.kind ?? "text",
  text: `${block?.text ?? ""} ${text.trim()}`,
});

const words = (text: string): ReactNode[] =>
  text.split(/(\*\*[^*]+\*\*|`[^`]+`)/).map((part, i) => {
    const key = `${i}${part}`;
    if (part.startsWith("**")) return <strong key={key}>{part.slice(2, -2)}</strong>;
    if (part.startsWith("`")) return <code key={key}>{part.slice(1, -1)}</code>;
    return part;
  });

export const ReleaseNotes = ({ text }: { text: string }) => (
  <div className="mt-2 grid max-h-72 gap-1.5 overflow-auto rounded-md border bg-panel p-3">
    {blocksOf(text).map(({ kind, text }) => {
      if (kind === "heading")
        return (
          <p key={text} className="mt-2 font-semibold">
            {text}
          </p>
        );
      return (
        <p
          key={text}
          className={kind === "item" ? "relative pl-4 before:absolute before:left-0 before:content-['•']" : ""}
        >
          {words(text)}
        </p>
      );
    })}
  </div>
);
