// Copies text that people carry to another place, and says so when the browser refuses.
import { useState } from "react";
import { Button } from "./ui/button";

export function CopyButton({ text, label }: { text: string; label: string }) {
  const [copied, setCopied] = useState<boolean | null>(null);
  const copy = () =>
    navigator.clipboard.writeText(text).then(
      () => setCopied(true),
      () => setCopied(false),
    );
  return (
    <>
      <Button look="go" onClick={copy}>
        {copied ? "Copied" : label}
      </Button>
      {copied === false && (
        <p role="alert" className="basis-full">
          Your browser did not allow copying. Select the text instead.
        </p>
      )}
    </>
  );
}
