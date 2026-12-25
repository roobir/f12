// The colours of the interface. Each browser remembers its own choice, so a wall screen can differ from a laptop.
// The colours are in themes.css; public/theme.js sets the choice before the page is drawn.
export const themes = [
  ["dark", "Deep slate"],
  ["black", "Black"],
  ["light", "Light"],
  ["green", "Dark green"],
  ["blue", "Dark blue"],
] as const;
export type Theme = (typeof themes)[number][0];

const place = "f12-theme"; // also in public/theme.js

export function currentTheme(): Theme {
  const set = document.documentElement.dataset.theme;
  return themes.find(([id]) => id === set)?.[0] ?? "dark";
}

export function chooseTheme(theme: Theme): void {
  document.documentElement.dataset.theme = theme;
  try {
    localStorage.setItem(place, theme);
  } catch {
    // Without storage the choice lasts until the page is loaded again.
  }
}
