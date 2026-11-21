import { LanguageDescription, StreamLanguage } from "@codemirror/language";

const d = (
  name: string,
  alias: string[],
  load: () => Promise<import("@codemirror/language").LanguageSupport>,
) => LanguageDescription.of({ name, alias, load });

/**
 * The languages fenced code blocks are highlighted in. Each loads the first
 * time a block names it, so the editor does not carry them all from the start.
 */
export const codeLanguages: LanguageDescription[] = [
  d("JavaScript", ["js", "jsx", "mjs", "cjs", "javascript"], () =>
    import("@codemirror/lang-javascript").then((m) => m.javascript({ jsx: true })),
  ),
  d("TypeScript", ["ts", "tsx", "typescript"], () =>
    import("@codemirror/lang-javascript").then((m) =>
      m.javascript({ jsx: true, typescript: true }),
    ),
  ),
  d("Python", ["py", "python"], () => import("@codemirror/lang-python").then((m) => m.python())),
  d("Java", ["java"], () => import("@codemirror/lang-java").then((m) => m.java())),
  d("JSON", ["json", "jsonc"], () => import("@codemirror/lang-json").then((m) => m.json())),
  d("HTML", ["html", "htm", "xml", "svg"], () =>
    import("@codemirror/lang-html").then((m) => m.html()),
  ),
  d("CSS", ["css", "scss"], () => import("@codemirror/lang-css").then((m) => m.css())),
  d("Go", ["go", "golang"], () => import("@codemirror/lang-go").then((m) => m.go())),
  d("Rust", ["rs", "rust"], () => import("@codemirror/lang-rust").then((m) => m.rust())),
  d("SQL", ["sql"], () => import("@codemirror/lang-sql").then((m) => m.sql())),
  d("YAML", ["yaml", "yml", "toml"], () => import("@codemirror/lang-yaml").then((m) => m.yaml())),
  d("Shell", ["sh", "bash", "zsh", "shell", "console"], async () => {
    const { shell } = await import("@codemirror/legacy-modes/mode/shell");
    const { LanguageSupport } = await import("@codemirror/language");
    return new LanguageSupport(StreamLanguage.define(shell));
  }),
];
