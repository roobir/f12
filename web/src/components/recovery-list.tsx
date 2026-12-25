// New recovery codes, shown once so that people can save them.
import { CopyButton } from "./copy-button";
import { Button } from "./ui/button";

export const RecoveryList = ({ codes, onDone }: { codes: string[]; onDone: () => void }) => (
  <div className="grid gap-4">
    <p>
      If you lose your phone, each of these lets you sign in once. Keep them where you do not need the phone to read
      them. They are not shown again.
    </p>
    <ul className="grid gap-x-6 gap-y-1 rounded-md border border-control bg-panel px-3 py-2.5 font-mono sm:grid-cols-2">
      {codes.map((code) => (
        <li key={code}>{code}</li>
      ))}
    </ul>
    <div className="flex flex-wrap items-center gap-2">
      <CopyButton text={codes.join("\n")} label="Copy codes" />
      <Button onClick={onDone}>I saved them</Button>
    </div>
  </div>
);
