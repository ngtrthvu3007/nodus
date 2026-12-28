import { HighlightStyle } from "@codemirror/language";
import { tags } from "@lezer/highlight";
import { EditorView } from "codemirror";

// The app's CSS variables, so the editor follows light and dark mode.
const color = (name: string) => `var(--nodus-color-${name})`;

// A transparent border keeps adjacent code blocks apart; a margin would confuse the editor's line measuring.
// The radius is taller than wide so the clipped corner is still a circle.
const BLOCK_GAP = "calc(var(--spacing) * 1.5)";
const BLOCK_RADIUS = "var(--nodus-radius-md)";
const BLOCK_RADIUS_TALL = `${BLOCK_RADIUS} calc(${BLOCK_RADIUS} + ${BLOCK_GAP})`;

export const editorTheme = EditorView.theme({
  // The editor scrolls inside, not the page.
  "&": {
    height: "100%",
    backgroundColor: color("surface"),
    color: color("fg"),
    fontSize: "var(--nodus-font-size-lg)",
  },
  // A layer above the text: a plain outline is covered by the background of code blocks.
  "&.cm-focused": { outline: "none" },
  "&.cm-focused::after": {
    content: '""',
    position: "absolute",
    inset: "0",
    zIndex: "10",
    border: `1px solid color-mix(in srgb, ${color("primary")} 50%, transparent)`,
    pointerEvents: "none",
  },
  // justifyContent: centers the line numbers together with the text column.
  ".cm-scroller": { fontFamily: "var(--nodus-font-sans)", lineHeight: "1.75", justifyContent: "center" },
  // About 80 characters wide (ADR-001 §5).
  ".cm-content": {
    caretColor: color("fg"),
    padding: "calc(var(--spacing) * 6)",
    minHeight: "100%",
    maxWidth: "calc(80ch + var(--spacing) * 12)",
  },
  ".cm-gutters": { backgroundColor: "transparent", border: "none", color: color("fg-subtle") },
  ".cm-lineNumbers .cm-gutterElement": {
    display: "flex",
    alignItems: "center",
    justifyContent: "flex-end",
    padding: "0 calc(var(--spacing) * 2) 0 calc(var(--spacing) * 4)",
    fontSize: "var(--nodus-font-size)",
  },
  ".cm-activeLineGutter": { backgroundColor: "transparent", color: color("fg") },
  ".cm-placeholder": { color: color("fg-subtle") },
  ".cm-code-line": {
    fontFamily: "var(--nodus-font-mono)",
    fontSize: "0.9em",
    backgroundColor: "var(--nodus-code-bg)",
    padding: "0 calc(var(--spacing) * 4)",
  },
  // Taller, so the line number can be centered with the text.
  ".cm-code-first": {
    lineHeight: "2.6",
    borderTop: `${BLOCK_GAP} solid transparent`,
    backgroundClip: "padding-box",
    borderTopLeftRadius: BLOCK_RADIUS_TALL,
    borderTopRightRadius: BLOCK_RADIUS_TALL,
  },
  ".cm-code-last": {
    lineHeight: "2.6",
    borderBottom: `${BLOCK_GAP} solid transparent`,
    backgroundClip: "padding-box",
    borderBottomLeftRadius: BLOCK_RADIUS_TALL,
    borderBottomRightRadius: BLOCK_RADIUS_TALL,
  },
  ".cm-inline-code": {
    color: "var(--nodus-code-text)",
    fontFamily: "var(--nodus-font-mono)",
    fontSize: "0.9em",
    backgroundColor: "var(--nodus-code-bg)",
    borderRadius: "var(--nodus-radius-sm)",
    padding: "0 0.35em",
  },
  // CodeMirror's own list is unreadable in dark mode.
  ".cm-tooltip.cm-tooltip-autocomplete": {
    backgroundColor: color("elevated"),
    border: `1px solid ${color("border")}`,
    borderRadius: "var(--nodus-radius-md)",
    overflow: "hidden",
  },
  ".cm-tooltip.cm-tooltip-autocomplete > ul": {
    fontFamily: "var(--nodus-font-sans)",
    fontSize: "var(--nodus-font-size)",
  },
  ".cm-tooltip.cm-tooltip-autocomplete > ul > li": { color: color("fg"), padding: "2px calc(var(--spacing) * 3)" },
  ".cm-tooltip.cm-tooltip-autocomplete > ul > li[aria-selected]": {
    backgroundColor: color("primary-soft"),
    color: color("fg"),
  },
  ".cm-completionDetail": { color: color("fg-subtle"), marginLeft: "calc(var(--spacing) * 2)" },
  ".cm-cursor": { borderLeftColor: color("fg") },
  "&.cm-focused > .cm-scroller > .cm-selectionLayer .cm-selectionBackground, .cm-selectionBackground": {
    backgroundColor: color("primary-soft"),
  },
});

export const editorHighlight = HighlightStyle.define([
  { tag: tags.heading1, fontSize: "var(--nodus-font-size-h1)", fontWeight: "600" },
  { tag: tags.heading2, fontSize: "var(--nodus-font-size-h2)", fontWeight: "600" },
  { tag: tags.heading3, fontSize: "var(--nodus-font-size-h3)", fontWeight: "600" },
  { tag: [tags.heading4, tags.heading5, tags.heading6], fontWeight: "600" },
  { tag: tags.strong, fontWeight: "600" },
  { tag: tags.emphasis, fontStyle: "italic" },
  { tag: tags.strikethrough, textDecoration: "line-through" },
  { tag: [tags.link, tags.url], color: color("link") },
  { tag: tags.quote, color: color("fg-muted") },
  { tag: [tags.processingInstruction, tags.contentSeparator], color: color("fg-subtle") },
  // Shell commands and $variables have no other highlight.
  { tag: tags.standard(tags.variableName), color: color("link") },
  { tag: tags.special(tags.variableName), color: color("info") },
  { tag: [tags.keyword, tags.operator], color: color("primary") },
  { tag: [tags.string, tags.regexp], color: color("success") },
  { tag: [tags.number, tags.bool, tags.null], color: color("warning") },
  { tag: [tags.typeName, tags.className, tags.propertyName, tags.attributeName], color: color("info") },
  { tag: [tags.function(tags.variableName), tags.function(tags.propertyName), tags.tagName], color: color("link") },
  { tag: tags.comment, color: color("fg-subtle"), fontStyle: "italic" },
  { tag: tags.invalid, color: color("error") },
]);
