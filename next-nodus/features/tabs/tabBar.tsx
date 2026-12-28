"use client";

import { Tabs } from "antd";
import { NodeIcon } from "@/features/tree";
import { useSidebarStore } from "@/shared/stores";
import type { TreeNode } from "@/shared/types";
import { useSortableTabBar, useTabs } from "./hooks";

const TabLabel = ({ kind, name }: Pick<TreeNode, "kind" | "name">) => (
  <span className="flex max-w-44 items-center gap-1.5" title={name}>
    <NodeIcon kind={kind} className="size-4" />
    <span className="truncate">{name}</span>
  </span>
);

// The button that opens the sidebar floats over the left corner, so the bar makes room.
export const TabBar = () => {
  const { tabNodes, activeId, select, close, move } = useTabs();
  const isSidebarCollapsed = useSidebarStore((state) => state.width === 0);
  const renderTabBar = useSortableTabBar({ tabIds: tabNodes.map(({ id }) => id), onMove: move });

  // One tab would only repeat the title right below it.
  if (tabNodes.length < 2) return null;

  return (
    <Tabs
      type="editable-card"
      size="small"
      hideAdd
      activeKey={activeId}
      items={tabNodes.map(({ id, kind, name }) => ({ key: id, label: <TabLabel kind={kind} name={name} /> }))}
      renderTabBar={renderTabBar}
      onChange={select}
      onEdit={(key, action) => {
        if (action === "remove" && typeof key === "string") close(key);
      }}
      classNames={{
        root: `nodus-tab-bar shrink-0 bg-canvas pt-2 ${activeId === undefined ? "nodus-tab-bar-idle" : ""}`,
        header: "mb-0",
      }}
      className={`border-b border-border-muted pr-2 transition-[padding] duration-300 ${
        isSidebarCollapsed ? "pl-14" : "pl-2"
      }`}
    />
  );
};
