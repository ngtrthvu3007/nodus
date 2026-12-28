import { createPortal } from "react-dom";
import { Markdown, type WikiResolver } from "@/features/editor";
import { THEME_MODE } from "@/shared/theme";

const OWN_HEADING = /^\s*# /;

type PrintDocProps = {
  title: string;
  source: string;
  resolveWikiLink: WikiResolver;
};

// In <body> so the print style can hide the whole app.
export const PrintDoc = ({ title, source, resolveWikiLink }: PrintDocProps) => {
  // Otherwise the title would print twice.
  const hasOwnHeading = OWN_HEADING.test(source);

  return createPortal(
    <div className="nodus-print-root nodus-light hidden print:block">
      {!hasOwnHeading && <h1 className="mb-6 text-h1 font-semibold">{title}</h1>}
      <Markdown source={source} resolveWikiLink={resolveWikiLink} mode={THEME_MODE.light} />
    </div>,
    document.body,
  );
};
