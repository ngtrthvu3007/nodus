"use client";

import { Skeleton } from "antd";
import { useEffect, useRef } from "react";
import { LoadError } from "@/shared/components";
import type { ThemeMode } from "@/shared/theme";
import { useMarkdownClicks, useMarkdownEnhance, useMarkdownHtml } from "./hooks";
import type { OutlineItem } from "./lib/headings";
import type { WikiResolver } from "./lib/wikiLinks";

type MarkdownProps = {
  source: string;
  resolveWikiLink: WikiResolver;
  onOutlineChange?: (outline: OutlineItem[]) => void;
  mode?: ThemeMode;
};

export const Markdown = ({ source, resolveWikiLink, onOutlineChange, mode }: MarkdownProps) => {
  const bodyRef = useRef<HTMLDivElement>(null);
  const { rendered, failed, retry } = useMarkdownHtml(source, resolveWikiLink);
  const { onClick, zoomModal } = useMarkdownClicks();
  useMarkdownEnhance(bodyRef, rendered?.html, mode);

  const outline = rendered?.outline;
  useEffect(() => {
    onOutlineChange?.(outline ?? []);
  }, [outline, onOutlineChange]);

  if (failed) return <LoadError title="Could not render the preview" onRetry={retry} />;

  if (!rendered) return <Skeleton active title={false} paragraph={{ rows: 3 }} />;

  return (
    <>
      {/* Safe: renderMarkdown filters the HTML through an allowlist. */}
      <div
        ref={bodyRef}
        onClick={onClick}
        className="markdown-body text-doc"
        dangerouslySetInnerHTML={{ __html: rendered.html }}
      />

      {zoomModal}
    </>
  );
};
