import { DndContext, PointerSensor, closestCenter, useSensor, useSensors, type DragEndEvent } from "@dnd-kit/core";
import { SortableContext, useSortable, type SortingStrategy } from "@dnd-kit/sortable";
import type { TabsProps } from "antd";
import { cloneElement, type HTMLAttributes, type ReactElement, type Ref } from "react";

type TabNodeProps = HTMLAttributes<HTMLElement> & { ref?: Ref<HTMLElement> };

type UseSortableTabBarInput = {
  tabIds: string[];
  onMove: (id: string, overId: string) => void;
};

const assignRef = (ref: Ref<HTMLElement> | undefined, element: HTMLElement | null) => {
  if (typeof ref === "function") ref(element);
  else if (ref) ref.current = element;
};

// The drop line shows the target, so the other tabs stay still.
const keepInPlace: SortingStrategy = () => null;

const SortableTabNode = ({ id, node }: { id: string; node: ReactElement<TabNodeProps> }) => {
  const { listeners, setNodeRef, transform, transition, isDragging, isOver, index, activeIndex } = useSortable({ id });
  const dropSide = activeIndex < index ? "after" : "before";
  const dropClass = isOver && !isDragging ? `nodus-tab-drop-${dropSide}` : "";

  const setRef = (element: HTMLElement | null) => {
    // antd measures its tabs through this ref.
    assignRef(node.props.ref, element);
    setNodeRef(element);
  };

  return cloneElement(node, {
    ref: setRef,
    className: [node.props.className, dropClass].filter(Boolean).join(" "),
    style: {
      ...node.props.style,
      transform: transform ? `translate3d(${Math.round(transform.x)}px, ${Math.round(transform.y)}px, 0)` : undefined,
      // antd's 0.3s transition makes the dragged tab trail the pointer.
      transition: isDragging ? "none" : transition,
    },
    ...listeners,
  });
};

// No keyboard sensor: antd's tabs take those keys. useTabShortcuts reorders by keyboard.
export const useSortableTabBar = ({ tabIds, onMove }: UseSortableTabBarInput) => {
  // 8px, so a plain click still selects the tab.
  const sensors = useSensors(useSensor(PointerSensor, { activationConstraint: { distance: 8 } }));

  const onDragEnd = ({ active, over }: DragEndEvent) => {
    if (over && active.id !== over.id) onMove(String(active.id), String(over.id));
  };

  // antd types the node as ReactElement<unknown>; it is a div.
  const renderTabBar: NonNullable<TabsProps["renderTabBar"]> = (barProps, DefaultTabBar) => (
    <DndContext sensors={sensors} collisionDetection={closestCenter} onDragEnd={onDragEnd}>
      <SortableContext items={tabIds} strategy={keepInPlace}>
        <DefaultTabBar {...barProps}>
          {(node) => <SortableTabNode key={node.key} id={String(node.key)} node={node as ReactElement<TabNodeProps>} />}
        </DefaultTabBar>
      </SortableContext>
    </DndContext>
  );

  return renderTabBar;
};
