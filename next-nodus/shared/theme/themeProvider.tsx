"use client";

import { createContext, use, useCallback, useMemo, useSyncExternalStore, type ReactNode } from "react";
import { flushSync } from "react-dom";
import { DEFAULT_THEME_MODE, THEME_COOKIE, THEME_COOKIE_MAX_AGE, isThemeMode, type ThemeMode } from "./tokens";

type ThemeContextValue = {
  mode: ThemeMode;
  setMode: (mode: ThemeMode, origin?: Element) => void;
};

type ThemeProviderProps = {
  initialMode: ThemeMode;
  children: ReactNode;
};

const ThemeContext = createContext<ThemeContextValue | null>(null);

// Turns CSS transitions off so every element switches at once.
const SWITCHING_CLASS = "theme-switching";

const REVEAL_DURATION_MS = 450;

// The head script sets `data-theme` before hydration, so React reads it as an external store.
const listeners = new Set<() => void>();

const subscribe = (onChange: () => void) => {
  listeners.add(onChange);
  return () => {
    listeners.delete(onChange);
  };
};

const getThemeMode = (): ThemeMode => {
  const { theme } = document.documentElement.dataset;
  return isThemeMode(theme) ? theme : DEFAULT_THEME_MODE;
};

const storeThemeMode = (mode: ThemeMode) => {
  document.documentElement.dataset.theme = mode;
  document.cookie = `${THEME_COOKIE}=${mode}; path=/; max-age=${THEME_COOKIE_MAX_AGE}; samesite=lax`;
  listeners.forEach((notify) => notify());
};

const prefersReducedMotion = () => matchMedia("(prefers-reduced-motion: reduce)").matches;

const revealFrom = (origin: Element | undefined) => {
  const rect = origin?.getBoundingClientRect();
  const x = rect ? rect.left + rect.width / 2 : innerWidth / 2;
  const y = rect ? rect.top + rect.height / 2 : innerHeight / 2;
  const radius = Math.hypot(Math.max(x, innerWidth - x), Math.max(y, innerHeight - y));

  document.documentElement.animate(
    { clipPath: [`circle(0px at ${x}px ${y}px)`, `circle(${radius}px at ${x}px ${y}px)`] },
    { duration: REVEAL_DURATION_MS, easing: "ease-in-out", pseudoElement: "::view-transition-new(root)" },
  );
};

export const ThemeProvider = ({ initialMode, children }: ThemeProviderProps) => {
  const mode = useSyncExternalStore(subscribe, getThemeMode, () => initialMode);

  const setMode = useCallback((next: ThemeMode, origin?: Element) => {
    const root = document.documentElement;
    // flushSync: antd and Tailwind colors must change in the same update.
    const apply = () => flushSync(() => storeThemeMode(next));
    const finish = () => requestAnimationFrame(() => root.classList.remove(SWITCHING_CLASS));

    root.classList.add(SWITCHING_CLASS);

    if (!document.startViewTransition || prefersReducedMotion()) {
      apply();
      finish();
      return;
    }

    const transition = document.startViewTransition(apply);
    transition.ready.then(() => revealFrom(origin));
    transition.finished.finally(finish);
  }, []);

  const value = useMemo(() => ({ mode, setMode }), [mode, setMode]);

  return <ThemeContext value={value}>{children}</ThemeContext>;
};

export const useThemeMode = () => {
  const context = use(ThemeContext);
  if (!context) {
    throw new Error("useThemeMode must be used inside ThemeProvider");
  }
  return context;
};
