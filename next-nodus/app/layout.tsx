import type { Metadata } from "next";
import { Geist, Geist_Mono } from "next/font/google";
import { cookies } from "next/headers";
import { Suspense, type ReactNode } from "react";
import { SessionGate } from "@/features/auth";
import { SearchPanel } from "@/features/search";
import { TabBar } from "@/features/tabs";
import { TreeView } from "@/features/tree";
import { WorkspaceOnly, WorkspacePageGate, WorkspaceSwitcher } from "@/features/workspace";
import { DEFAULT_THEME_MODE, THEME_COOKIE, isThemeMode, themeInitScript } from "@/shared/theme";
import { Providers } from "./providers";
import "./globals.css";

const geistSans = Geist({
  variable: "--font-geist-sans",
  subsets: ["latin", "vietnamese"],
});

const geistMono = Geist_Mono({
  variable: "--font-geist-mono",
  subsets: ["latin"],
});

// SessionGate waits for GET /me, so no page can render instantly; without this Next reports every page.
export const instant = false;

export const metadata: Metadata = {
  title: { default: "Nodus", template: "%s · Nodus" },
  description: "Write linked technical docs.",
};

// The cookie lets the server render antd in the user's mode.
const ThemedProviders = async ({ children }: { children: ReactNode }) => {
  const stored = (await cookies()).get(THEME_COOKIE)?.value;
  return <Providers initialMode={isThemeMode(stored) ? stored : DEFAULT_THEME_MODE}>{children}</Providers>;
};

const RootLayout = ({ children }: LayoutProps<"/">) => (
  // suppressHydrationWarning: themeInitScript sets data-theme before React hydrates
  <html lang="en" suppressHydrationWarning className={`${geistSans.variable} ${geistMono.variable} h-full antialiased`}>
    <head>
      <script dangerouslySetInnerHTML={{ __html: themeInitScript }} />
    </head>
    <body className="flex min-h-full flex-col overflow-hidden">
      {/* cacheComponents allows runtime data (theme cookie, antd's random cache id) only in Suspense. */}
      <Suspense fallback={null}>
        <ThemedProviders>
          <SessionGate
            sidebar={
              <div className="flex flex-col gap-3">
                <WorkspaceSwitcher />
                <WorkspaceOnly>
                  <SearchPanel>
                    <TreeView />
                  </SearchPanel>
                </WorkspaceOnly>
              </div>
            }
            tabs={
              <WorkspaceOnly>
                <TabBar />
              </WorkspaceOnly>
            }>
            <WorkspacePageGate>{children}</WorkspacePageGate>
          </SessionGate>
        </ThemedProviders>
      </Suspense>
    </body>
  </html>
);

export default RootLayout;
