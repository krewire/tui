import { App, PromptIO } from "@krewire/tui";
import { bold, sanitize } from "@krewire/tui-term";

export function createTuiApp(write?: (line: string) => void): App {
  const outFn = write ?? ((line: string) => console.log(line));
  const prompt = new PromptIO({ write: outFn });

  return new App({
    name: "krewire-tui",
    summary: "Polyglot Krewire TUI runner powered by @krewire/tui",
    write: outFn,
  })
    .register({
      name: "info",
      summary: "Print sanitized terminal banner",
      run: ({ write: out }) => {
        out(sanitize(bold("krewire-tui ready", false)));
        return 0;
      },
    })
    .register({
      name: "demo",
      summary: "Render prompt components",
      run: () => {
        prompt.intro("Krewire TUI");
        prompt.note("Zero-dependency polyglot TUI components.", "Prompt Suite");
        prompt.table(["Component", "Runtime"], [["@krewire/tui", "TypeScript"]]);
        prompt.progress("Ready", 10, 10, 20);
        prompt.outro("All components active.");
        return 0;
      },
    });
}
