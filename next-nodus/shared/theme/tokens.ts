import type { ThemeConfig, theme as antdTheme } from "antd";

// antd derives shades from colorPrimary, so colors are hex. Neutrals are set by hand: derived ones look muddy.

type AntdTheme = typeof antdTheme;
type SeedToken = NonNullable<ThemeConfig["token"]>;
type Algorithm = AntdTheme["darkAlgorithm"];

export const THEME_MODE = { light: "light", dark: "dark" } as const;
export type ThemeMode = (typeof THEME_MODE)[keyof typeof THEME_MODE];
export const THEME_MODES = Object.values(THEME_MODE);
export const DEFAULT_THEME_MODE: ThemeMode = THEME_MODE.light;

// A cookie, not localStorage, so the server can render the right mode.
export const THEME_COOKIE = "nodus-theme";
export const THEME_COOKIE_MAX_AGE = 60 * 60 * 24 * 365;

export const isThemeMode = (value: unknown): value is ThemeMode => THEME_MODES.some((mode) => mode === value);

export const getOppositeThemeMode = (mode: ThemeMode): ThemeMode =>
  mode === THEME_MODE.dark ? THEME_MODE.light : THEME_MODE.dark;

// antd's default headings (38/30/24) are too loud for long docs.
const baseToken = {
  fontFamily: "var(--font-geist-sans), system-ui, -apple-system, 'Segoe UI', sans-serif",
  fontFamilyCode: "var(--font-geist-mono), ui-monospace, SFMono-Regular, Menlo, monospace",
  fontSize: 14,
  fontSizeSM: 12,
  fontSizeLG: 16,
  fontSizeHeading1: 32,
  fontSizeHeading2: 24,
  fontSizeHeading3: 20,
  fontSizeHeading4: 18,
  fontSizeHeading5: 16,
  controlHeight: 34,
  controlHeightSM: 26,
  controlHeightLG: 40,
  borderRadius: 8,
} satisfies SeedToken;

const components: ThemeConfig["components"] = {
  Tree: { titleHeight: 30 },
};

const modeToken: Record<ThemeMode, SeedToken> = {
  light: {
    colorPrimary: "#2563eb",
    colorTextBase: "#0f172a",
    colorBgLayout: "#f1f5f9",
    colorBgContainer: "#ffffff",
    colorBgElevated: "#ffffff",
    colorBorder: "#d9e0e8",
    colorBorderSecondary: "#e9eef4",
  },
  dark: {
    // Brand blue with 20% white, to stay bright on gray.
    colorPrimary: "#629bf8",
    colorTextBase: "#ececee",
    colorBgLayout: "#212226",
    colorBgContainer: "#27282d",
    colorBgElevated: "#303136",
    colorBorder: "#46474e",
    colorBorderSecondary: "#37383e",
    // The bright accent needs dark text for contrast.
    colorTextLightSolid: "#111216",
  },
};

const withAlpha = (hex: string, alpha: number) => {
  const [r, g, b] = [1, 3, 5].map((start) => parseInt(hex.slice(start, start + 2), 16));
  return `rgba(${r}, ${g}, ${b}, ${alpha})`;
};

// antd's dark algorithm dulls the brand color and turns its soft backgrounds into heavy blocks.
const vividDarkPrimary =
  (lightAlgorithm: Algorithm): Algorithm =>
  (seed, mapToken) => {
    const vivid = lightAlgorithm(seed);
    return {
      ...mapToken!,
      colorPrimary: vivid.colorPrimary,
      colorPrimaryHover: vivid.colorPrimaryHover,
      colorPrimaryActive: vivid.colorPrimaryActive,
      colorPrimaryBg: withAlpha(seed.colorPrimary, 0.16),
      colorPrimaryBgHover: withAlpha(seed.colorPrimary, 0.24),
      colorPrimaryBorder: withAlpha(seed.colorPrimary, 0.45),
      colorLink: vivid.colorPrimaryHover,
      colorLinkHover: vivid.colorPrimaryBorderHover,
      colorLinkActive: vivid.colorPrimary,
    };
  };

// `theme` is passed in to keep antd's runtime out of this module (the token script runs in Node).
export const buildThemeConfig = (antd: AntdTheme, mode: ThemeMode): ThemeConfig => {
  const colors = modeToken[mode];
  const token = { ...baseToken, ...colors, colorLink: colors.colorPrimary };
  const algorithm =
    mode === THEME_MODE.dark ? [antd.darkAlgorithm, vividDarkPrimary(antd.defaultAlgorithm)] : antd.defaultAlgorithm;

  // One CSS-variable scope per mode, or the server's light block would override the dark one.
  // Tooltip: its gray bubble needs light text, unlike the bright brand fills.
  const themed =
    mode === THEME_MODE.dark ? { ...components, Tooltip: { colorTextLightSolid: colors.colorTextBase } } : components;

  return { token, algorithm, components: themed, cssVar: { key: `nodus-${mode}` } };
};
