"use client";

import type { InputRef } from "antd";
import { useRef, type KeyboardEvent } from "react";

const getLinks = (root: HTMLElement | null) => (root ? [...root.querySelectorAll("a")] : []);

export const useSearchKeyboard = (clear: () => void) => {
  const inputRef = useRef<InputRef>(null);
  const resultsRef = useRef<HTMLDivElement>(null);

  // The button unmounts with the results, so focus would be lost.
  const clearAndFocus = () => {
    clear();
    inputRef.current?.focus();
  };

  const getFirst = () => getLinks(resultsRef.current)[0];
  // A dimmed list is for the previous text, so its first doc may not match.
  const onSearch = () => {
    if (resultsRef.current?.querySelector("[aria-busy=true]")) return;
    getFirst()?.click();
  };

  const onInputKeyDown = (event: KeyboardEvent<HTMLElement>) => {
    const first = getFirst();

    if (event.key === "Escape") {
      clear();
    } else if (event.key === "ArrowDown" && first) {
      event.preventDefault();
      first.focus();
    }
  };

  const onResultsKeyDown = (event: KeyboardEvent<HTMLElement>) => {
    if (event.key !== "ArrowDown" && event.key !== "ArrowUp") return;

    event.preventDefault();
    const links = getLinks(resultsRef.current);
    const current = links.findIndex((link) => link === document.activeElement);
    const next = current + (event.key === "ArrowDown" ? 1 : -1);

    if (next < 0) inputRef.current?.focus();
    else links[Math.min(next, links.length - 1)]?.focus();
  };

  return { inputRef, resultsRef, clearAndFocus, onSearch, onInputKeyDown, onResultsKeyDown };
};
