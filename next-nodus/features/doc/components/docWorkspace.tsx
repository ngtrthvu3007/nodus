import { Splitter } from "antd";
import { useRef, useState, type ReactNode, type RefObject } from "react";
import type { MarkdownEditorHandle } from "@/features/editor";
import { useIsCompactScreen } from "@/shared/hooks";
import { useDocViewStore } from "@/shared/stores";
import { EditorPanel } from "./editorPanel";
import { PreviewPanel } from "./previewPanel";

type DocWorkspaceProps = {
  docId: string;
  title: string;
  content: string;
  onChange: (content: string) => void;
  editorRef: RefObject<MarkdownEditorHandle | null>;
  saveIndicator: ReactNode;
  footer?: ReactNode;
};

type PanelSize = string | number;

const DEFAULT_SIZES: PanelSize[] = ["55%", "45%"];
const PREVIEW_COLLAPSED_SIZES: PanelSize[] = ["100%", 0];
const EDITOR_HIDDEN_SIZES: PanelSize[] = [0, "100%"];
const COLLAPSIBLE = { motion: true };

const isCollapsed = (size: PanelSize | undefined) => Number.parseFloat(String(size)) === 0;

const getInitialSizes = (isCompact: boolean, isPreviewShown: boolean) => {
  if (!isCompact) return DEFAULT_SIZES;

  return isPreviewShown ? EDITOR_HIDDEN_SIZES : PREVIEW_COLLAPSED_SIZES;
};

// The panels never scroll themselves: a panel scrollbar changes the wrap width and makes scrollbars flicker.
// The min-w classes keep a collapsed preview from being squeezed to zero width.
export const DocWorkspace = ({
  docId,
  title,
  content,
  onChange,
  editorRef,
  saveIndicator,
  footer,
}: DocWorkspaceProps) => {
  const isCompact = useIsCompactScreen();
  const isPreviewShown = useDocViewStore((state) => state.isPreviewShown);
  const setPreviewShown = useDocViewStore((state) => state.setPreviewShown);
  const [sizes, setSizes] = useState<PanelSize[]>(getInitialSizes(isCompact, isPreviewShown));
  const expandedSizesRef = useRef<PanelSize[]>(DEFAULT_SIZES);
  const [editorSize, previewSize] = sizes;
  const isPreviewCollapsed = isCollapsed(previewSize);
  const isEditorHidden = isCollapsed(editorSize);

  const collapsePreview = () => {
    expandedSizesRef.current = sizes;
    setPreviewShown(false);
    setSizes(PREVIEW_COLLAPSED_SIZES);
  };

  const showPreviewOnly = () => {
    setPreviewShown(true);
    setSizes(EDITOR_HIDDEN_SIZES);
  };

  const expandPreview = () => {
    if (isCompact) showPreviewOnly();
    else setSizes(expandedSizesRef.current);
  };

  // The other layout's sizes could leave the editor hidden.
  const [wasCompact, setWasCompact] = useState(isCompact);
  if (wasCompact !== isCompact) {
    setWasCompact(isCompact);
    setSizes(getInitialSizes(isCompact, isPreviewShown));
  }

  return (
    <Splitter
      collapsible={COLLAPSIBLE}
      onResize={setSizes}
      className="nodus-doc-splitter min-h-0 flex-1 overflow-hidden border-t border-border-muted">
      {/* @container: the save status sizes itself by this panel's width. */}
      <Splitter.Panel size={editorSize} min={isCompact ? 0 : 320} className="@container overflow-hidden bg-surface">
        <EditorPanel
          content={content}
          onChange={onChange}
          editorRef={editorRef}
          saveIndicator={saveIndicator}
          isHidden={isEditorHidden}
          isPreviewCollapsed={isPreviewCollapsed}
          onExpandPreview={expandPreview}
        />
      </Splitter.Panel>

      <Splitter.Panel
        size={previewSize}
        min={isCompact ? 0 : 280}
        resizable={!isPreviewCollapsed && !isCompact}
        className="overflow-hidden bg-surface">
        <PreviewPanel
          docId={docId}
          title={title}
          content={content}
          footer={footer}
          isHidden={isPreviewCollapsed}
          onCollapse={collapsePreview}
        />
      </Splitter.Panel>
    </Splitter>
  );
};
