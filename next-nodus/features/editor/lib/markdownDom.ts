import type { MouseEvent } from "react";
import { THEME_MODE, type ThemeMode } from "@/shared/theme";
import { HEADING_ID_PREFIX } from "./headings";
import { WIKI_LINK_CLASS } from "./wikiLinks";

const SCROLL_MS = 650;

let scrollFrame = 0;

export const getScroller = (element: Element) => {
  let node = element.parentElement;
  while (node && node.scrollHeight <= node.clientHeight) node = node.parentElement;

  return node ?? document.documentElement;
};

const easeInOut = (progress: number) => (progress < 0.5 ? 4 * progress ** 3 : 1 - (-2 * progress + 2) ** 3 / 2);

// The browser's own smooth scroll is short and cannot be slowed down.
const scrollSmoothly = (target: Element) => {
  const scroller = getScroller(target);
  const from = scroller.scrollTop;
  const distance = target.getBoundingClientRect().top - scroller.getBoundingClientRect().top;
  const startedAt = performance.now();

  const step = (now: number) => {
    const progress = Math.min((now - startedAt) / SCROLL_MS, 1);
    scroller.scrollTop = from + distance * easeInOut(progress);
    if (progress < 1) scrollFrame = requestAnimationFrame(step);
  };

  cancelAnimationFrame(scrollFrame);
  scrollFrame = requestAnimationFrame(step);
};

export const scrollToHeading = (container: ParentNode, slug: string, isSmooth = false) => {
  const target = container.querySelector(`#${CSS.escape(`${HEADING_ID_PREFIX}${slug}`)}`);
  if (!target) return;

  const isReducedMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  if (isSmooth && !isReducedMotion) scrollSmoothly(target);
  else target.scrollIntoView();
};

export const scrollToHash = (container: ParentNode) => {
  try {
    const slug = decodeURIComponent(window.location.hash.slice(1));
    if (slug) scrollToHeading(container, slug);
  } catch {
    // A broken escape such as %E0%A4%A throws.
  }
};

// A plain click would reload the page and lose the unsaved text; modifier clicks are left to the browser.
export const getWikiLinkHref = (event: MouseEvent<HTMLElement>) => {
  const isPlainClick = event.button === 0 && !event.metaKey && !event.ctrlKey && !event.shiftKey && !event.altKey;
  const target = event.target instanceof Element ? event.target : null;
  const anchor = target?.closest<HTMLAnchorElement>(`a.${WIKI_LINK_CLASS}`);

  return isPlainClick && anchor ? anchor.getAttribute("href") : null;
};

// One handler on the container, since the HTML is not React.
export const copyCodeFromClick = async (event: MouseEvent<HTMLElement>) => {
  const button = event.target instanceof Element ? event.target.closest<HTMLElement>("[data-copy]") : null;
  const code = button?.closest("figure")?.querySelector("pre");
  if (!button || !code) return;

  try {
    await navigator.clipboard.writeText(code.textContent ?? "");
    button.textContent = "Copied";
  } catch {
    button.textContent = "Copy failed";
  }

  setTimeout(() => {
    button.textContent = "Copy";
  }, 1500);
};

export const getZoomedDiagram = (event: MouseEvent<HTMLElement>) => {
  const button = event.target instanceof Element ? event.target.closest("[data-zoom]") : null;
  const source = button?.closest(".nodus-diagram")?.querySelector("svg");
  if (!source) return null;

  // Mermaid's inline max-width would keep the zoomed view small.
  const svg = source.cloneNode(true) as SVGElement;
  svg.style.removeProperty("max-width");

  return svg.outerHTML;
};

type DrawMermaidInput = {
  container: HTMLElement;
  mode: ThemeMode;
  isStale: () => boolean;
};

// Redrawing is slow and every edit rebuilds the HTML.
const svgCache = new Map<string, string>();
let drawCount = 0;

const getCacheKey = (mode: ThemeMode, source: string) => `${mode}:${source}`;

// data-source lets a theme change redraw.
const restoreCached = (blocks: HTMLElement[], mode: ThemeMode) =>
  blocks.filter((block) => {
    const source = block.dataset.source ?? block.textContent ?? "";
    block.dataset.source = source;

    const cached = svgCache.get(getCacheKey(mode, source));
    if (cached) block.innerHTML = cached;

    return !cached;
  });

// Cached diagrams go back at once, so typing does not flash the source text.
export const drawMermaid = async ({ container, mode, isStale }: DrawMermaidInput) => {
  const blocks = Array.from(container.querySelectorAll<HTMLElement>("pre.nodus-mermaid"));
  const missing = restoreCached(blocks, mode);
  if (!missing.length) return;

  const { default: mermaid } = await import("mermaid");
  // strict: encodes HTML in labels and disables click handlers.
  mermaid.initialize({ startOnLoad: false, securityLevel: "strict", theme: mode === THEME_MODE.dark ? "dark" : "default" });

  for (const block of missing) {
    const source = block.dataset.source ?? "";

    try {
      if (!(await mermaid.parse(source, { suppressErrors: true }))) continue;

      const { svg } = await mermaid.render(`mermaid-${drawCount++}`, source);
      if (isStale()) return;

      svgCache.set(getCacheKey(mode, source), svg);
      block.innerHTML = svg;
    } catch {
      // A syntax error keeps the source text.
    }
  }
};
