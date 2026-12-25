// The field for a one-time code, or for a recovery code when the phone is gone.
import { useState } from "react";
import { Field } from "./form";
import { Input } from "./ui/controls";

type Props = { value: string; onChange: (code: string) => void; recovery?: boolean; autoFocus?: boolean };

export function CodeInput({ value, onChange, recovery = true, autoFocus }: Props) {
  const [lost, setLost] = useState(false);
  const swap = () => {
    setLost(!lost);
    onChange("");
  };
  return (
    <div>
      <Field
        label={lost ? "Recovery code" : "One-time code"}
        help={lost ? "One of the codes you saved. Each works once." : "The six digits your authenticator app shows."}
      >
        {(c) => (
          <Input
            {...c}
            key={String(lost)}
            mono
            value={value}
            onChange={(e) => onChange(e.target.value)}
            inputMode={lost ? "text" : "numeric"}
            autoComplete={lost ? "off" : "one-time-code"}
            autoCapitalize="characters"
            autoFocus={autoFocus || lost}
          />
        )}
      </Field>
      {recovery && (
        <button type="button" onClick={swap} className="mt-2 text-[13px] link">
          {lost ? "Use the authenticator app" : "Use a recovery code"}
        </button>
      )}
    </div>
  );
}
