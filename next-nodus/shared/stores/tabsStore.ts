import { arrayMove } from "@dnd-kit/sortable";
import { create } from "zustand";
import { persist } from "zustand/middleware";
import { readStorage } from "@/shared/utils";

type TabsState = {
  tabIds: string[];
  activeId: string | undefined;
  activateTab: (id: string | undefined) => void;
  // Returns the id of the tab to show next.
  closeTabs: (ids: string[]) => string | undefined;
  moveTab: (id: string, overId: string) => void;
};

export const getTabsStorageKey = (workspaceId: string) => `nodus:tabs:${workspaceId}`;

export const hasStoredTabs = (storageKey: string) => readStorage(storageKey) !== null;

const insertAfterActive = (tabIds: string[], newId: string, activeId: string | undefined) => {
  const activeIndex = tabIds.findIndex((id) => id === activeId);
  if (activeIndex === -1) return [...tabIds, newId];

  return tabIds.toSpliced(activeIndex + 1, 0, newId);
};

const getNextTab = (tabIds: string[], closedIds: string[], closedActiveId: string) => {
  const isStillOpen = (id: string) => !closedIds.includes(id);
  const tabsFromActive = tabIds.slice(tabIds.indexOf(closedActiveId));

  return tabsFromActive.find(isStillOpen) ?? tabIds.findLast(isStillOpen);
};

export const useTabsStore = create<TabsState>()(
  persist(
    (set, get) => ({
      tabIds: [],
      activeId: undefined,

      activateTab: (id) => {
        const { tabIds, activeId } = get();
        const isNewTab = id !== undefined && !tabIds.includes(id);

        if (isNewTab) set({ tabIds: insertAfterActive(tabIds, id, activeId), activeId: id });
        else set({ activeId: id });
      },

      closeTabs: (ids) => {
        const { tabIds, activeId } = get();
        const remainingIds = tabIds.filter((id) => !ids.includes(id));
        const isActiveClosed = activeId !== undefined && ids.includes(activeId);
        const nextActiveId = isActiveClosed ? getNextTab(tabIds, ids, activeId) : activeId;

        set({ tabIds: remainingIds, activeId: nextActiveId });
        return nextActiveId;
      },

      moveTab: (id, overId) => {
        const { tabIds } = get();
        const fromIndex = tabIds.indexOf(id);
        const toIndex = tabIds.indexOf(overId);

        set({ tabIds: arrayMove(tabIds, fromIndex, toIndex) });
      },
    }),
    {
      name: getTabsStorageKey(""),
      // The server renders no tabs; useTabs loads them after mount.
      skipHydration: true,
      // activeId comes from the URL, so browser tabs can share one list.
      partialize: ({ tabIds }) => ({ tabIds }),
    },
  ),
);
