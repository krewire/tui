import { App } from "@krewire/tui";
import { bold, sanitize } from "@krewire/tui-term";

export function createTuiApp(write?: (line: string) => void): App {
  return new App({
    name: "krewire-tui",
    summary: "Polyglot Krewire TUI runner powered by @krewire/tui",
    ...(write ? { write } : {}),
  }).register({
    name: "info",
    summary: "Print sanitized terminal banner",
    run: ({ write: out }) => {
      out(sanitize(bold("krewire-tui ready", false)));
      return 0;
    },
  });
}
