// Chooses the colours of the interface, with a small sample of each.
import { useState } from "react";
import { chooseTheme, currentTheme, themes } from "@/lib/theme";

export function ThemePicker() {
  const [chosen, setChosen] = useState(currentTheme);
  return (
    <fieldset>
      <legend className="label mb-1.5">Colours: {themes.find(([id]) => id === chosen)?.[1]}</legend>
      <div className="flex gap-1.5">
        {themes.map(([id, name]) => (
          <label
            key={id}
            title={name}
            className="relative cursor-pointer rounded-md p-0.5 has-checked:ring-2 has-checked:ring-text has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-text"
          >
            <input
              type="radio"
              name="theme"
              aria-label={name}
              className="sr-only"
              checked={id === chosen}
              onChange={() => {
                chooseTheme(id);
                setChosen(id);
              }}
            />
            <span data-theme={id} className="grid size-6 place-items-center rounded-md border border-control bg-canvas">
              <span className="size-2.5 rounded-full bg-traffic" />
            </span>
          </label>
        ))}
      </div>
    </fieldset>
  );
}
