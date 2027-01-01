"use client";

import type { ReactNode } from "react";
import { ThemeProvider, type ThemeMode } from "@/shared/theme";
import { AntdProvider } from "./antdProvider";
import { QueryProvider } from "./queryProvider";

type ProvidersProps = {
  initialMode: ThemeMode;
  children: ReactNode;
};

export const Providers = ({ initialMode, children }: ProvidersProps) => (
  <ThemeProvider initialMode={initialMode}>
    <AntdProvider>
      <QueryProvider>{children}</QueryProvider>
    </AntdProvider>
  </ThemeProvider>
);
