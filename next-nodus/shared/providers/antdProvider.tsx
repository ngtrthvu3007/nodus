"use client";

import { AntdRegistry } from "@ant-design/nextjs-registry";
import { App, ConfigProvider, theme } from "antd";
import { useMemo, type ReactNode } from "react";
import { buildThemeConfig, useThemeMode } from "@/shared/theme";

export const AntdProvider = ({ children }: { children: ReactNode }) => {
  const { mode } = useThemeMode();
  const themeConfig = useMemo(() => buildThemeConfig(theme, mode), [mode]);

  return (
    <AntdRegistry layer>
      <ConfigProvider theme={themeConfig} modal={{ centered: true }}>
        <App notification={{ placement: "bottomRight" }}>{children}</App>
      </ConfigProvider>
    </AntdRegistry>
  );
};
