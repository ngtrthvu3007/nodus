import { create } from "zustand";

type DocViewState = {
  // Shared, so following a link in the preview keeps the next doc in preview.
  isPreviewShown: boolean;
  setPreviewShown: (isShown: boolean) => void;
};

export const useDocViewStore = create<DocViewState>((set) => ({
  isPreviewShown: false,
  setPreviewShown: (isPreviewShown) => set({ isPreviewShown }),
}));
