"use client";

import { useSyncExternalStore } from "react";

// The server cannot know the screen, so it renders the wide layout.
const getServerSnapshot = () => false;

const createMaxWidthHook = (maxWidth: number) => {
  const query = `(max-width: ${maxWidth}px)`;

  const subscribe = (onChange: () => void) => {
    const list = window.matchMedia(query);
    list.addEventListener("change", onChange);
    return () => list.removeEventListener("change", onChange);
  };

  const getSnapshot = () => window.matchMedia(query).matches;

  const useMatchesQuery = () => useSyncExternalStore(subscribe, getSnapshot, getServerSnapshot);

  return useMatchesQuery;
};

// Tailwind's `md`.
export const useIsNarrowScreen = createMaxWidthHook(767);

// Tailwind's `lg`.
export const useIsCompactScreen = createMaxWidthHook(1023);
