"use client";

import { AntdRegistry } from "@ant-design/nextjs-registry";
import { MutationCache, QueryCache, QueryClient, QueryClientProvider, type QueryKey } from "@tanstack/react-query";
import { App, ConfigProvider, theme } from "antd";
import { useMemo, useState, type ReactNode } from "react";
import { CURRENT_USER_KEY, isEmailNotVerified, isUnauthenticated } from "@/features/auth";
import { ThemeProvider, buildThemeConfig, useThemeMode, type ThemeMode } from "@/shared/theme";

type ProvidersProps = {
  initialMode: ThemeMode;
  children: ReactNode;
};

const isAccessLost = (error: unknown) => isUnauthenticated(error) || isEmailNotVerified(error);

const isCurrentUserQuery = (queryKey: QueryKey) => queryKey[0] === CURRENT_USER_KEY[0];

const shouldRetry = (failureCount: number, error: unknown) => !isAccessLost(error) && failureCount < 1;

const createQueryClient = () => {
  // SessionGate then shows the login page or the verify screen.
  const reloadCurrentUser = () => {
    queryClient.invalidateQueries({ queryKey: CURRENT_USER_KEY });
  };

  const handleQueryError = (error: unknown, queryKey: QueryKey) => {
    // Otherwise its own failure would reload it forever.
    if (isCurrentUserQuery(queryKey)) return;

    if (isAccessLost(error)) reloadCurrentUser();
  };

  const handleMutationError = (error: unknown) => {
    if (isAccessLost(error)) reloadCurrentUser();
  };

  const queryClient: QueryClient = new QueryClient({
    queryCache: new QueryCache({ onError: (error, query) => handleQueryError(error, query.queryKey) }),
    mutationCache: new MutationCache({ onError: handleMutationError }),
    defaultOptions: { queries: { staleTime: 30_000, retry: shouldRetry, refetchOnWindowFocus: false } },
  });

  return queryClient;
};

const AntdProviders = ({ children }: { children: ReactNode }) => {
  const [queryClient] = useState(createQueryClient);
  const { mode } = useThemeMode();
  const themeConfig = useMemo(() => buildThemeConfig(theme, mode), [mode]);

  return (
    // `layer` lets Tailwind utilities override antd.
    <AntdRegistry layer>
      <ConfigProvider theme={themeConfig} modal={{ centered: true }}>
        <App notification={{ placement: "bottomRight" }}>
          <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
        </App>
      </ConfigProvider>
    </AntdRegistry>
  );
};

export const Providers = ({ initialMode, children }: ProvidersProps) => (
  <ThemeProvider initialMode={initialMode}>
    <AntdProviders>{children}</AntdProviders>
  </ThemeProvider>
);
