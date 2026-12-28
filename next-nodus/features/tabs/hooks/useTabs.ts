import { useParams, useRouter } from "next/navigation";
import { useCallback, useEffect, useRef } from "react";
import { useTree, useTreeModel } from "@/features/tree";
import { PAGE_ROUTES } from "@/shared/constants";
import { useWorkspaceId } from "@/shared/hooks";
import { getTabsStorageKey, hasStoredTabs, useTabsStore } from "@/shared/stores";
import { useTabShortcuts } from "./useTabShortcuts";

export const useTabs = () => {
  const router = useRouter();
  const workspaceId = useWorkspaceId();
  const { id: routeId } = useParams<{ id?: string }>();
  // Tells a doc deleted now from one deleted before.
  const shownIdRef = useRef<string | undefined>(undefined);
  const routeIdRef = useRef(routeId);
  useEffect(() => {
    routeIdRef.current = routeId;
  }, [routeId]);
  const { data } = useTree();
  const { nodesById } = useTreeModel(data);
  const { tabIds, activeId, activateTab, closeTabs, moveTab } = useTabsStore();

  const getHref = useCallback(
    (id: string | undefined) => {
      const node = id === undefined ? undefined : nodesById.get(id);
      return node ? PAGE_ROUTES.node(workspaceId, node.kind, node.id) : PAGE_ROUTES.workspace(workspaceId);
    },
    [workspaceId, nodesById],
  );

  const closeAndShow = useCallback(
    (ids: string[]) => router.replace(getHref(closeTabs(ids))),
    [router, getHref, closeTabs],
  );

  // persist writes on every setState, so clearing the list first would overwrite the workspace's saved tabs.
  useEffect(() => {
    const storageKey = getTabsStorageKey(workspaceId);
    useTabsStore.persist.setOptions({ name: storageKey });

    if (hasStoredTabs(storageKey)) useTabsStore.persist.rehydrate();
    else useTabsStore.setState({ tabIds: [] });

    // Another browser tab changed the list.
    const onStorage = (event: StorageEvent) => {
      if (event.key !== useTabsStore.persist.getOptions().name) return;
      useTabsStore.persist.rehydrate();
      if (routeIdRef.current) useTabsStore.getState().activateTab(routeIdRef.current);
    };
    window.addEventListener("storage", onStorage);
    return () => window.removeEventListener("storage", onStorage);
  }, [workspaceId]);

  useEffect(() => {
    if (!data) return;

    const deletedIds = useTabsStore.getState().tabIds.filter((id) => !nodesById.has(id));
    // A URL that is already deleted when the page loads keeps its 404.
    const isShownDocDeleted = routeId !== undefined && shownIdRef.current === routeId && deletedIds.includes(routeId);
    shownIdRef.current = routeId !== undefined && nodesById.has(routeId) ? routeId : undefined;

    if (isShownDocDeleted) closeAndShow(deletedIds);
    else if (deletedIds.length) closeTabs(deletedIds);

    // A doc that was just created opens once the tree has it.
    if (!routeId || nodesById.has(routeId)) activateTab(routeId);
  }, [data, nodesById, routeId, closeAndShow, activateTab, closeTabs]);

  const tabNodes = tabIds.map((id) => nodesById.get(id)).filter((node) => node !== undefined);

  const close = (id: string) => {
    if (id === activeId) closeAndShow([id]);
    else closeTabs([id]);
  };

  const select = (id: string) => router.push(getHref(id));

  useTabShortcuts({ tabIds: tabNodes.map(({ id }) => id), activeId, select, close, move: moveTab });

  return { tabNodes, activeId, select, close, move: moveTab };
};
