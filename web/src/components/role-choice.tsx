// Choosing a role, with what each one may do.
import type { Role } from "@/api/types";
import { roles } from "@/lib/roles";

export const RoleChoice = ({ value, onChange }: { value: Role; onChange: (role: Role) => void }) => (
  <fieldset className="grid gap-2">
    <legend className="mb-1.5 font-medium">Role</legend>
    {roles.map((r) => (
      <label
        key={r.value}
        className="flex cursor-pointer gap-2.5 rounded-lg border border-control px-3 py-2 has-checked:border-accent has-checked:bg-panel"
      >
        <input
          type="radio"
          name="role"
          className="accent-accent"
          checked={value === r.value}
          onChange={() => onChange(r.value)}
        />
        <span>
          <span className="font-medium">{r.label}</span>
          <span className="block text-[13px] text-muted">{r.about}</span>
        </span>
      </label>
    ))}
  </fieldset>
);
