import { autocompletion } from "@codemirror/autocomplete";
import { markdown, markdownLanguage } from "@codemirror/lang-markdown";
import { LanguageDescription, syntaxHighlighting } from "@codemirror/language";
import { languages } from "@codemirror/language-data";
import { highlightActiveLineGutter, keymap, lineNumbers, placeholder } from "@codemirror/view";
import { EditorView, minimalSetup } from "codemirror";
import { useCallback, useEffect, useRef, type RefObject } from "react";
import { codeBlockLines, inlineCodeMarks } from "../lib/editorMarks";
import { editorHighlight, editorTheme } from "../lib/editorTheme";
import { formatMarkdown, getFormattedCaret } from "../lib/formatMarkdown";
import { mermaidDescription } from "../lib/mermaidLanguage";
import { wikiCompletion, type WikiFetchers } from "../lib/wikiCompletion";

// language-data has no "svg" (it is xml) and no "mermaid".
const CODE_LANGUAGES = [...languages, mermaidDescription];
const getCodeLanguage = (info: string) =>
  LanguageDescription.matchLanguageName(CODE_LANGUAGES, info === "svg" ? "xml" : info, true);

// A click beside the narrow text column lands on the scroller, so the caret is placed by hand.
const focusFromMargin = (view: EditorView, event: MouseEvent) => {
  const { scrollDOM } = view;
  const isOnScrollbar = event.clientX > scrollDOM.getBoundingClientRect().left + scrollDOM.clientWidth;
  if (event.target !== scrollDOM || isOnScrollbar) return;

  event.preventDefault();
  view.dispatch({ selection: { anchor: view.posAtCoords({ x: event.clientX, y: event.clientY }, false) } });
  view.focus();
};

// One undo step. The focus goes back to the editor, not the Format button.
const formatView = (view: EditorView) => {
  view.focus();

  const before = view.state.doc.toString();
  const after = formatMarkdown(before);
  if (after === before) return;

  const caret = getFormattedCaret(before, view.state.selection.main.head, after);
  view.dispatch({
    changes: { from: 0, to: before.length, insert: after },
    selection: { anchor: caret },
    scrollIntoView: true,
  });
};

type UseCodeMirrorInput = {
  hostRef: RefObject<HTMLElement | null>;
  value: string;
  onChange: (value: string) => void;
  wikiFetchers: WikiFetchers;
};

// minimalSetup: no folding, and no autocomplete other than the wiki-links.
export const useCodeMirror = ({ hostRef, value, onChange, wikiFetchers }: UseCodeMirrorInput) => {
  const valueRef = useRef(value);
  const onChangeRef = useRef(onChange);
  const wikiFetchersRef = useRef(wikiFetchers);
  const viewRef = useRef<EditorView | null>(null);

  // The editor is built once, so its listeners read the latest handlers from here.
  // Next hides a page you left and rebuilds the editor on return: it must start from the current text.
  useEffect(() => {
    valueRef.current = value;
    onChangeRef.current = onChange;
    wikiFetchersRef.current = wikiFetchers;
  }, [value, onChange, wikiFetchers]);

  useEffect(() => {
    const host = hostRef.current;
    if (!host) return;

    const view = new EditorView({
      parent: host,
      doc: valueRef.current,
      extensions: [
        minimalSetup,
        lineNumbers(),
        highlightActiveLineGutter(),
        markdown({ base: markdownLanguage, codeLanguages: getCodeLanguage }),
        syntaxHighlighting(editorHighlight),
        codeBlockLines,
        inlineCodeMarks,
        editorTheme,
        autocompletion({ override: [wikiCompletion(wikiFetchersRef)] }),
        keymap.of([
          {
            key: "Shift-Alt-f",
            run: (view) => {
              formatView(view);
              return true;
            },
          },
        ]),
        placeholder("Start writing in Markdown…"),
        EditorView.lineWrapping,
        EditorView.contentAttributes.of({ "aria-label": "Markdown editor" }),
        EditorView.updateListener.of((update) => {
          if (update.docChanged) onChangeRef.current(update.state.doc.toString());
        }),
      ],
    });

    viewRef.current = view;
    const handleMarginClick = (event: MouseEvent) => focusFromMargin(view, event);
    view.scrollDOM.addEventListener("mousedown", handleMarginClick);

    return () => {
      view.scrollDOM.removeEventListener("mousedown", handleMarginClick);
      view.destroy();
      viewRef.current = null;
    };
  }, [hostRef]);

  const format = useCallback(() => {
    if (viewRef.current) formatView(viewRef.current);
  }, []);

  // One undo step, so undo brings back the replaced text.
  const replaceText = useCallback((text: string) => {
    const view = viewRef.current;
    if (!view) return;

    view.dispatch({ changes: { from: 0, to: view.state.doc.length, insert: text }, scrollIntoView: true });
  }, []);

  return { format, replaceText };
};
