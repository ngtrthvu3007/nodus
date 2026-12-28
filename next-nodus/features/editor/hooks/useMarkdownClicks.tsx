import { Modal } from "antd";
import { useRouter } from "next/navigation";
import { useState, type MouseEvent } from "react";
import { copyCodeFromClick, getWikiLinkHref, getZoomedDiagram } from "../lib/markdownDom";

// Wiki-links open through the router so unsaved text is not lost.
export const useMarkdownClicks = () => {
  const router = useRouter();
  const [zoomed, setZoomed] = useState<string | null>(null);

  const onClick = (event: MouseEvent<HTMLElement>) => {
    copyCodeFromClick(event);

    const diagram = getZoomedDiagram(event);
    if (diagram) setZoomed(diagram);

    const href = getWikiLinkHref(event);
    if (href) {
      event.preventDefault();
      router.push(href);
    }
  };

  const zoomModal = (
    <Modal open={zoomed !== null} onCancel={() => setZoomed(null)} footer={null} width="90vw" title="Diagram">
      <div className="nodus-zoomed" dangerouslySetInnerHTML={{ __html: zoomed ?? "" }} />
    </Modal>
  );

  return { onClick, zoomModal };
};
