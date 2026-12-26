// The first question for a new certificate: who vouches for it?
import type { ReactNode } from "react";

export type Way = "order" | "own" | "self" | "request" | "import";

const ways: readonly (readonly [Way, string, string])[] = [
  [
    "order",
    "Let's Encrypt",
    "Free and trusted by every device. For a domain of your own at a DNS service that F12 knows.",
  ],
  [
    "own",
    "F12's own authority",
    "For names inside your network. You trust it once on each device, and F12 renews by itself.",
  ],
  ["self", "Self-signed", "Made at once and for any name. Every browser warns, for every site."],
  ["request", "Your company's authority", "F12 makes the key and a request (CSR), and takes the signed answer."],
  ["import", "Import", "You already have a certificate and its key."],
];

export const AddCertificate = ({ onChoose, note }: { onChoose: (way: Way) => void; note?: ReactNode }) => (
  <>
    {note}
    <ul className="grid gap-2">
      {ways.map(([way, title, text]) => (
        <li key={way}>
          <button
            type="button"
            onClick={() => onChoose(way)}
            className="w-full rounded-md border border-control px-4 py-3 text-left transition hover:border-text hover:bg-panel"
          >
            <span className="block font-medium">{title}</span>
            <span className="block text-[13px] text-muted">{text}</span>
          </button>
        </li>
      ))}
    </ul>
  </>
);
