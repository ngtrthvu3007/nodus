import { syntaxTree } from "@codemirror/language";
import { Decoration } from "@codemirror/view";
import { EditorView } from "codemirror";

type Ranges = ReturnType<Decoration["range"]>[];

// A highlight style cannot do this: a loaded code language replaces the markdown code text.
// ponytail: recomputed on every document change; fine until documents get very long.
const decorateNodes = (names: string[], build: (state: EditorView["state"], from: number, to: number) => Ranges) =>
  EditorView.decorations.compute(["doc"], (state) => {
    const ranges: Ranges = [];

    syntaxTree(state).iterate({
      enter: (node) => {
        if (!names.includes(node.name)) return;

        ranges.push(...build(state, node.from, node.to));
        return false;
      },
    });

    return Decoration.set(ranges);
  });

const getLineClass = (isFirst: boolean, isLast: boolean) =>
  `cm-code-line${isFirst ? " cm-code-first" : ""}${isLast ? " cm-code-last" : ""}`;

export const codeBlockLines = decorateNodes(["FencedCode", "CodeBlock"], (state, from, to) => {
  const first = state.doc.lineAt(from).number;
  const last = state.doc.lineAt(to).number;

  return Array.from({ length: last - first + 1 }, (_, index) => {
    const number = first + index;
    const decoration = Decoration.line({ class: getLineClass(number === first, number === last) });

    return decoration.range(state.doc.line(number).from);
  });
});

const INLINE_CODE = Decoration.mark({ class: "cm-inline-code" });

// Backticks included, so the padding sits at both ends.
export const inlineCodeMarks = decorateNodes(["InlineCode"], (_state, from, to) => [INLINE_CODE.range(from, to)]);
