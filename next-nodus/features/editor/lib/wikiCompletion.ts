import type { Completion, CompletionSource } from "@codemirror/autocomplete";
import type { RefObject } from "react";
import type { DocHeading, DocSuggestion } from "@/shared/types";
import { WIKI_CLOSE, WIKI_HEADING_SEPARATOR, WIKI_OPEN } from "./wikiLinks";

export type WikiFetchers = {
  suggest: (query: string) => Promise<DocSuggestion[]>;
  getHeadings: (docId: string) => Promise<DocHeading[]>;
};

const OPEN_LINK = /\[\[[^\]\n]*/;

// Replaces the closing brackets already there when editing a link.
const applyWikiRef =
  (text: string): Completion["apply"] =>
  (view, _completion, from, to) => {
    const hasClose = view.state.sliceDoc(to, to + WIKI_CLOSE.length) === WIKI_CLOSE;

    view.dispatch({
      changes: { from, to: hasClose ? to + WIKI_CLOSE.length : to, insert: `${text}${WIKI_CLOSE}` },
      selection: { anchor: from + text.length + WIKI_CLOSE.length },
      userEvent: "input.complete",
    });
  };

const toDocOption = ({ ref, path }: DocSuggestion): Completion => ({
  label: ref,
  detail: path,
  apply: applyWikiRef(ref),
});

const toHeadingOption = ({ text }: DocHeading): Completion => ({ label: text, apply: applyWikiRef(text) });

// filter: false because the server already filtered the docs.
export const wikiCompletion =
  (fetchersRef: RefObject<WikiFetchers>): CompletionSource =>
  async (context) => {
    const match = context.matchBefore(OPEN_LINK);
    if (!match) return null;

    const { suggest, getHeadings } = fetchersRef.current;
    const typed = match.text.slice(WIKI_OPEN.length);
    const separatorAt = typed.indexOf(WIKI_HEADING_SEPARATOR);
    const from = match.from + WIKI_OPEN.length;

    if (separatorAt === -1) {
      const docs = await suggest(typed);
      return context.aborted ? null : { from, filter: false, options: docs.map(toDocOption) };
    }

    const ref = typed.slice(0, separatorAt).trim().toLowerCase();
    const docs = await suggest(ref);
    const doc = docs.find((item) => item.ref.toLowerCase() === ref);
    if (!doc) return null;

    const headings = await getHeadings(doc.id);
    return context.aborted
      ? null
      : { from: from + separatorAt + WIKI_HEADING_SEPARATOR.length, options: headings.map(toHeadingOption) };
  };
