// Form controls in the F12 style. The native select is kept: it works everywhere, also on phones.
import { Switch as RadixSwitch } from "radix-ui";
import type { ComponentProps, ReactNode } from "react";
import { cn } from "@/lib/utils";

const box =
  "w-full rounded-md border border-control bg-input px-2.5 py-1.5 text-text placeholder:text-muted disabled:opacity-60 aria-invalid:border-stop";

type Mono = { mono?: boolean };

export const Input = ({ className, mono, ...props }: ComponentProps<"input"> & Mono) => (
  <input className={cn(box, mono && "font-mono text-[13px]", className)} spellCheck={false} {...props} />
);

export const Textarea = ({ className, mono, ...props }: ComponentProps<"textarea"> & Mono) => (
  <textarea className={cn(box, "min-h-20", mono && "font-mono text-[13px]", className)} spellCheck={false} {...props} />
);

type SelectProps = Omit<ComponentProps<"select">, "onChange"> & {
  options: readonly (readonly [value: string, label: string])[];
  onChange: (value: string) => void;
};

export const Select = ({ className, options, onChange, ...props }: SelectProps) => (
  <select className={cn(box, "pr-8", className)} onChange={(e) => onChange(e.target.value)} {...props}>
    {options.map(([value, label]) => (
      <option key={value} value={value}>
        {label}
      </option>
    ))}
  </select>
);

type SwitchProps = {
  id: string;
  label: string;
  checked: boolean;
  disabled?: boolean;
  onChange: (on: boolean) => void;
  children?: ReactNode;
};

/** A switch with its label and an explanation of what it does. */
export const Switch = ({ id, label, checked, disabled, onChange, children }: SwitchProps) => (
  <div className="flex gap-3 border-t py-3 first:border-t-0">
    <RadixSwitch.Root
      id={id}
      checked={checked}
      disabled={disabled}
      onCheckedChange={onChange}
      className="mt-0.5 h-5 w-9 flex-none rounded-full border border-control bg-input transition-colors data-[state=checked]:border-accent data-[state=checked]:bg-accent disabled:cursor-not-allowed disabled:opacity-50"
    >
      <RadixSwitch.Thumb className="block size-3 translate-x-1 rounded-full bg-muted transition-transform data-[state=checked]:translate-x-[18px] data-[state=checked]:bg-on-accent" />
    </RadixSwitch.Root>
    <div>
      <label htmlFor={id} className="font-medium">
        {label}
      </label>
      {children && <p className="text-[13px] text-muted">{children}</p>}
    </div>
  </div>
);
