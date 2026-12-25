// Asks for the password again, before an action that an open browser alone should not allow.
import { Field } from "./form";
import { Input } from "./ui/controls";

export const PasswordField = ({ value, onChange }: { value: string; onChange: (password: string) => void }) => (
  <Field label="Your password">
    {(c) => (
      <Input
        {...c}
        type="password"
        autoComplete="current-password"
        value={value}
        onChange={(e) => onChange(e.target.value)}
      />
    )}
  </Field>
);
