import { useEffect, useState, type ReactNode } from "react";
import { highlightCode, tagHighlighter, tags as t } from "@lezer/highlight";
import { codeLanguages } from "../editor/languages";

const highlighter = tagHighlighter([
  { tag: [t.keyword, t.operatorKeyword, t.modifier, t.controlKeyword], class: "hl-kw" },
  { tag: [t.string, t.special(t.string), t.regexp], class: "hl-str" },
  { tag: [t.number, t.bool, t.null, t.atom], class: "hl-num" },
  { tag: [t.comment, t.lineComment, t.blockComment], class: "hl-com" },
  {
    tag: [
      t.function(t.variableName),
      t.function(t.propertyName),
      t.definition(t.function(t.variableName)),
    ],
    class: "hl-fn",
  },
  { tag: [t.typeName, t.className, t.namespace], class: "hl-type" },
  { tag: [t.tagName, t.angleBracket], class: "hl-tag" },
  { tag: [t.propertyName, t.attributeName], class: "hl-prop" },
  { tag: [t.punctuation, t.bracket, t.operator], class: "hl-punct" },
]);

/** The language a file name asks for, by its extension ("rss.xml.ts" is TypeScript). */
function languageFor(file: string) {
  const ext = file.split(".").pop()?.toLowerCase() ?? "";
  return codeLanguages.find((l) => l.alias.includes(ext));
}

/**
 * Source code with syntax colours, for showing a file read-only. The language comes from the file's
 * extension; the same grammars as the editor's fenced blocks load the first time one is needed, and
 * until then (or for a language we don't have) the code shows plain.
 */
export function CodeBlock({
  code,
  file,
  className,
}: {
  code: string;
  file: string;
  className?: string;
}) {
  const [parts, setParts] = useState<ReactNode[] | null>(null);
  useEffect(() => {
    let live = true;
    setParts(null);
    const desc = languageFor(file);
    if (!desc) return;
    desc
      .load()
      .then((support) => {
        if (!live) return;
        const tree = support.language.parser.parse(code);
        const out: ReactNode[] = [];
        let n = 0;
        highlightCode(
          code,
          tree,
          highlighter,
          (text, cls) => {
            out.push(
              cls ? (
                <span key={n++} className={cls}>
                  {text}
                </span>
              ) : (
                text
              ),
            );
          },
          () => out.push("\n"),
        );
        setParts(out);
      })
      .catch(() => undefined);
    return () => {
      live = false;
    };
  }, [code, file]);
  return (
    <pre className={className}>
      <code>{parts ?? code}</code>
    </pre>
  );
}
