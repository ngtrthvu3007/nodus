import { useIsMutating, useMutation, useQuery, useQueryClient, type QueryClient } from "@tanstack/react-query";
import {
  createNode,
  deleteNode,
  exportDocs,
  exportNode,
  getTree,
  importDocs,
  moveNode,
  renameNode,
  type CreateNodeInput,
} from "@/api";
import { DOC_HEADINGS_KEY, DOC_LINKS_KEY } from "@/features/link";
import { SEARCH_KEY } from "@/features/search";
import { NODE_KIND } from "@/shared/constants";
import { useWorkspaceId } from "@/shared/hooks";
import type { ExportDocsRequest, ImportDocsRequest } from "@/shared/types";
import { saveFile } from "@/shared/utils";

export const useTree = () => {
  const workspaceId = useWorkspaceId();

  return useQuery({
    queryKey: ["tree", workspaceId],
    queryFn: ({ signal }) => getTree(workspaceId, signal),
    // Settings pages have no tree.
    enabled: Boolean(workspaceId),
    // Picks up changes made in another tab, through MCP or by a teammate.
    refetchOnWindowFocus: true,
  });
};

const TREE_QUERY_KEYS = ["tree", NODE_KIND.folder, NODE_KIND.doc, DOC_LINKS_KEY, DOC_HEADINGS_KEY, SEARCH_KEY];

// A tree change also affects children, prev/next, wiki-links and search results.
const invalidateTree = (queryClient: QueryClient) =>
  Promise.all(TREE_QUERY_KEYS.map((key) => queryClient.invalidateQueries({ queryKey: [key] })));

export const useCreateNode = () => {
  const queryClient = useQueryClient();
  const workspaceId = useWorkspaceId();

  return useMutation({
    mutationFn: (input: Omit<CreateNodeInput, "workspaceId">) => createNode({ ...input, workspaceId }),
    onSuccess: () => invalidateTree(queryClient),
  });
};

export const useRenameNode = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: renameNode,
    onSuccess: () => invalidateTree(queryClient),
  });
};

export const useMoveNode = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: moveNode,
    onSuccess: () => invalidateTree(queryClient),
  });
};

export const useExportNode = () => useMutation({ mutationFn: exportNode, onSuccess: saveFile });

export const useExportDocs = () => {
  const workspaceId = useWorkspaceId();

  return useMutation({
    mutationFn: (request: ExportDocsRequest) => exportDocs(workspaceId, request),
    onSuccess: saveFile,
  });
};

const IMPORT_MUTATION_KEY = ["import-docs"];

export const useImportDocs = () => {
  const queryClient = useQueryClient();
  const workspaceId = useWorkspaceId();

  return useMutation({
    mutationKey: IMPORT_MUTATION_KEY,
    mutationFn: (request: ImportDocsRequest) => importDocs(workspaceId, request),
    onSuccess: () => invalidateTree(queryClient),
  });
};

export const useIsImporting = () => useIsMutating({ mutationKey: IMPORT_MUTATION_KEY }) > 0;

export const useDeleteNode = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: deleteNode,
    onSuccess: (_result, { kind, id }) => {
      queryClient.removeQueries({ queryKey: [kind, id] });
      return invalidateTree(queryClient);
    },
  });
};
