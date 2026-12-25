// Sets the colours that were chosen in this browser before the page is drawn, so that nothing flashes. See src/lib/theme.ts.
try {
  document.documentElement.dataset.theme = localStorage.getItem("f12-theme") ?? "dark";
} catch {
  // This browser keeps nothing for F12, so it stays with the default colours.
}
