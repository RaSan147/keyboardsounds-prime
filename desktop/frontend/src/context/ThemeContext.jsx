import { createContext, useContext, useEffect, useMemo, useState } from 'react';

const ThemeContext = createContext();

const STORAGE_KEY = 'app-theme-state-v2';
const DEFAULT_THEME_ID = 'deep-slate';

const clamp = (value, min, max) => Math.min(max, Math.max(min, value));

const hexToRgb = (hex) => {
  const normalized = hex.replace('#', '');
  const validHex = normalized.length === 3
    ? normalized.split('').map((char) => char + char).join('')
    : normalized;

  const num = Number.parseInt(validHex, 16);
  return {
    r: (num >> 16) & 255,
    g: (num >> 8) & 255,
    b: num & 255,
  };
};

const toRgba = (hex, alpha) => {
  const { r, g, b } = hexToRgb(hex);
  return `rgba(${r}, ${g}, ${b}, ${alpha})`;
};

const shiftHex = (hex, amount) => {
  const { r, g, b } = hexToRgb(hex);
  const shifted = {
    r: clamp(r + amount, 0, 255),
    g: clamp(g + amount, 0, 255),
    b: clamp(b + amount, 0, 255),
  };

  return `#${[shifted.r, shifted.g, shifted.b]
    .map((channel) => channel.toString(16).padStart(2, '0'))
    .join('')}`;
};

const createThemeVariables = ({ mode, bgStart, bgMid, bgEnd, accent }) => {
  const isDark = mode !== 'light';
  const accentSecondary = shiftHex(accent, -28);
  const accentLight = shiftHex(accent, 34);
  const bgPrimary = toRgba(bgStart, 1);
  const bgSecondary = toRgba(bgEnd, 1);

  if (isDark) {
    return {
      '--bg-primary': bgPrimary,
      '--bg-secondary': bgSecondary,
      '--bg-gradient': `linear-gradient(140deg, ${bgStart} 0%, ${bgMid} 52%, ${bgEnd} 100%)`,
      '--bg-gradient-subtle': `radial-gradient(circle at 15% -10%, ${toRgba(accent, 0.2)} 0%, transparent 54%)`,
      '--sidebar-bg': `linear-gradient(180deg, ${toRgba(bgStart, 0.98)} 0%, ${toRgba(bgEnd, 0.98)} 100%)`,
      '--sidebar-border': 'rgba(255, 255, 255, 0.08)',
      '--sidebar-shadow': '4px 0 18px rgba(0, 0, 0, 0.38)',
      '--titlebar-bg': `linear-gradient(180deg, ${toRgba(bgStart, 0.88)} 0%, ${toRgba(bgEnd, 0.86)} 100%)`,
      '--titlebar-border': 'rgba(255, 255, 255, 0.12)',
      '--titlebar-shadow': '0 4px 16px rgba(0, 0, 0, 0.32)',
      '--card-bg': `linear-gradient(135deg, ${toRgba(bgMid, 0.52)} 0%, ${toRgba(bgEnd, 0.62)} 100%)`,
      '--card-border': 'rgba(255, 255, 255, 0.17)',
      '--card-shadow': '0 8px 32px rgba(0, 0, 0, 0.45)',
      '--card-highlight': 'rgba(255, 255, 255, 0.15)',
      '--status-box-bg': `linear-gradient(135deg, ${toRgba(bgStart, 0.42)} 0%, ${toRgba(bgEnd, 0.55)} 100%)`,
      '--menu-bg': `linear-gradient(135deg, ${toRgba(bgMid, 0.58)} 0%, ${toRgba(bgEnd, 0.72)} 100%)`,
      '--text-primary': '#ffffff',
      '--text-secondary': 'rgba(255, 255, 255, 0.72)',
      '--text-tertiary': 'rgba(255, 255, 255, 0.58)',
      '--text-muted': 'rgba(255, 255, 255, 0.45)',
      '--text-gradient': 'linear-gradient(135deg, #ffffff 0%, #c9dcff 100%)',
      '--accent-primary': accent,
      '--accent-secondary': accentSecondary,
      '--accent-light': accentLight,
      '--accent-primary-hover': shiftHex(accent, 18),
      '--accent-primary-dark': shiftHex(accent, -36),
      '--accent-bg': toRgba(accent, 0.22),
      '--accent-bg-hover': toRgba(accent, 0.34),
      '--accent-border': toRgba(accent, 0.42),
      '--accent-shadow': toRgba(accent, 0.4),
      '--input-bg': 'rgba(255, 255, 255, 0.1)',
      '--input-border': 'rgba(255, 255, 255, 0.25)',
      '--input-border-hover': 'rgba(255, 255, 255, 0.4)',
      '--hover-bg': 'rgba(255, 255, 255, 0.14)',
      '--hover-bg-light': 'rgba(255, 255, 255, 0.1)',
      '--scrollbar-track': 'rgba(255, 255, 255, 0.05)',
      '--scrollbar-thumb': 'rgba(255, 255, 255, 0.2)',
      '--scrollbar-thumb-hover': 'rgba(255, 255, 255, 0.3)',
      '--danger': 'rgba(239, 68, 68, 0.9)',
      '--danger-bg': 'rgba(239, 68, 68, 0.25)',
      '--icon-color': '#d5e3ff',
      '--resize-handle': 'rgba(255, 255, 255, 0.5)',
      '--dropdown-bg': toRgba(bgStart, 0.95),
      '--dropdown-border': 'rgba(255, 255, 255, 0.1)',
      '--dropdown-item-hover': toRgba(accent, 0.22),
      '--dropdown-item-selected': toRgba(accent, 0.3),
      '--control-button-color': 'rgba(255, 255, 255, 0.72)',
      '--control-button-color-hover': 'rgba(255, 255, 255, 0.95)',
    };
  }

  return {
    '--bg-primary': bgPrimary,
    '--bg-secondary': bgSecondary,
    '--bg-gradient': `linear-gradient(140deg, ${bgStart} 0%, ${bgMid} 52%, ${bgEnd} 100%)`,
    '--bg-gradient-subtle': `radial-gradient(circle at 15% -10%, ${toRgba(accent, 0.14)} 0%, transparent 60%)`,
    '--sidebar-bg': `linear-gradient(180deg, ${toRgba(bgStart, 0.98)} 0%, ${toRgba(bgEnd, 0.98)} 100%)`,
    '--sidebar-border': 'rgba(0, 0, 0, 0.08)',
    '--sidebar-shadow': '4px 0 16px rgba(4, 18, 45, 0.1)',
    '--titlebar-bg': `linear-gradient(180deg, ${toRgba(bgStart, 0.95)} 0%, ${toRgba(bgEnd, 0.95)} 100%)`,
    '--titlebar-border': 'rgba(0, 0, 0, 0.1)',
    '--titlebar-shadow': '0 4px 16px rgba(4, 18, 45, 0.08)',
    '--card-bg': `linear-gradient(135deg, ${toRgba('#ffffff', 0.9)} 0%, ${toRgba(bgEnd, 0.95)} 100%)`,
    '--card-border': 'rgba(7, 28, 65, 0.1)',
    '--card-shadow': '0 8px 32px rgba(4, 18, 45, 0.08)',
    '--card-highlight': 'rgba(255, 255, 255, 0.8)',
    '--status-box-bg': `linear-gradient(135deg, ${toRgba('#ffffff', 0.84)} 0%, ${toRgba(bgEnd, 0.9)} 100%)`,
    '--menu-bg': `linear-gradient(135deg, ${toRgba('#ffffff', 0.88)} 0%, ${toRgba(bgEnd, 0.92)} 100%)`,
    '--text-primary': '#1d304f',
    '--text-secondary': 'rgba(29, 48, 79, 0.82)',
    '--text-tertiary': 'rgba(29, 48, 79, 0.68)',
    '--text-muted': 'rgba(29, 48, 79, 0.48)',
    '--text-gradient': 'linear-gradient(135deg, #1d304f 0%, #385d8f 100%)',
    '--accent-primary': accent,
    '--accent-secondary': accentSecondary,
    '--accent-light': accentLight,
    '--accent-primary-hover': shiftHex(accent, 12),
    '--accent-primary-dark': shiftHex(accent, -32),
    '--accent-bg': toRgba(accent, 0.16),
    '--accent-bg-hover': toRgba(accent, 0.24),
    '--accent-border': toRgba(accent, 0.4),
    '--accent-shadow': toRgba(accent, 0.3),
    '--input-bg': 'rgba(5, 25, 56, 0.05)',
    '--input-border': 'rgba(5, 25, 56, 0.16)',
    '--input-border-hover': 'rgba(5, 25, 56, 0.28)',
    '--hover-bg': 'rgba(5, 25, 56, 0.1)',
    '--hover-bg-light': 'rgba(5, 25, 56, 0.06)',
    '--scrollbar-track': 'rgba(5, 25, 56, 0.04)',
    '--scrollbar-thumb': 'rgba(5, 25, 56, 0.18)',
    '--scrollbar-thumb-hover': 'rgba(5, 25, 56, 0.28)',
    '--danger': 'rgba(220, 38, 38, 0.9)',
    '--danger-bg': 'rgba(220, 38, 38, 0.15)',
    '--icon-color': '#3f5f91',
    '--resize-handle': 'rgba(5, 25, 56, 0.34)',
    '--dropdown-bg': toRgba('#ffffff', 0.98),
    '--dropdown-border': 'rgba(5, 25, 56, 0.1)',
    '--dropdown-item-hover': toRgba(accent, 0.13),
    '--dropdown-item-selected': toRgba(accent, 0.2),
    '--control-button-color': 'rgba(29, 48, 79, 0.7)',
    '--control-button-color-hover': 'rgba(29, 48, 79, 0.92)',
  };
};

const createThemeDefinition = ({ id, name, description, mode, bgStart, bgMid, bgEnd, accent, kind = 'preset' }) => ({
  id,
  name,
  description,
  mode,
  kind,
  colors: { bgStart, bgMid, bgEnd, accent },
  variables: createThemeVariables({ mode, bgStart, bgMid, bgEnd, accent }),
});

const presetThemes = [
  createThemeDefinition({
    id: 'deep-slate',
    name: 'Deep Slate',
    description: 'Darker neutral slate palette with subtle cool highlights.',
    mode: 'dark',
    bgStart: '#090d18',
    bgMid: '#171f34',
    bgEnd: '#1f2b47',
    accent: '#7ea8ff',
  }),
  createThemeDefinition({
    id: 'midnight-blue',
    name: 'Midnight Blue',
    description: 'Deep navy glassmorphism inspired by your reference image.',
    mode: 'dark',
    bgStart: '#071126',
    bgMid: '#0f1f3d',
    bgEnd: '#152b52',
    accent: '#4f9fff',
  }),
  createThemeDefinition({
    id: 'obsidian-indigo',
    name: 'Obsidian Indigo',
    description: 'High-contrast indigo dark profile with strong depth.',
    mode: 'dark',
    bgStart: '#050916',
    bgMid: '#101a3a',
    bgEnd: '#1f2e5c',
    accent: '#8d9cff',
  }),
  createThemeDefinition({
    id: 'storm-gray',
    name: 'Storm Gray',
    description: 'Neutral dark gray-blue preset for a softer look.',
    mode: 'dark',
    bgStart: '#0d1119',
    bgMid: '#1a2433',
    bgEnd: '#2c394f',
    accent: '#79a3de',
  }),
  createThemeDefinition({
    id: 'arctic-light',
    name: 'Arctic Light',
    description: 'Clean light workspace with cool blue accents.',
    mode: 'light',
    bgStart: '#f4f8ff',
    bgMid: '#e8f0ff',
    bgEnd: '#dfe8f8',
    accent: '#356fd1',
  }),
  createThemeDefinition({
    id: 'frost-light',
    name: 'Frost Light',
    description: 'Bright clean light preset with softer blue accents.',
    mode: 'light',
    bgStart: '#fbfdff',
    bgMid: '#edf4ff',
    bgEnd: '#e4ecfa',
    accent: '#4b7ccf',
  }),
];

const normalizeThemeState = (rawState) => {
  if (!rawState || typeof rawState !== 'object') {
    return { activeThemeId: DEFAULT_THEME_ID, customThemes: [] };
  }

  return {
    activeThemeId: typeof rawState.activeThemeId === 'string' ? rawState.activeThemeId : DEFAULT_THEME_ID,
    customThemes: Array.isArray(rawState.customThemes) ? rawState.customThemes : [],
  };
};

const buildCustomTheme = (input, existingId) => {
  const safeName = (input.name || 'Custom Theme').trim() || 'Custom Theme';
  const mode = input.mode === 'light' ? 'light' : 'dark';
  const customId = existingId || `custom-${Date.now()}`;

  return createThemeDefinition({
    id: customId,
    name: safeName,
    description: 'User-defined custom theme.',
    mode,
    bgStart: input.bgStart || '#071126',
    bgMid: input.bgMid || '#0f1f3d',
    bgEnd: input.bgEnd || '#152b52',
    accent: input.accent || '#4f9fff',
    kind: 'custom',
  });
};

export function ThemeProvider({ children }) {
  const [themeState, setThemeState] = useState(() => {
    try {
      const saved = localStorage.getItem(STORAGE_KEY);
      return normalizeThemeState(saved ? JSON.parse(saved) : null);
    } catch (error) {
      console.error('Failed to load saved theme state:', error);
      return { activeThemeId: DEFAULT_THEME_ID, customThemes: [] };
    }
  });

  const themes = useMemo(() => {
    const customDefinitions = themeState.customThemes.map((customTheme) => buildCustomTheme(customTheme, customTheme.id));
    return [...presetThemes, ...customDefinitions];
  }, [themeState.customThemes]);

  const activeTheme = useMemo(
    () => themes.find((entry) => entry.id === themeState.activeThemeId) || themes[0],
    [themeState.activeThemeId, themes],
  );

  useEffect(() => {
    if (!activeTheme) return;

    const root = document.documentElement;
    Object.entries(activeTheme.variables).forEach(([token, value]) => {
      root.style.setProperty(token, value);
    });
    root.setAttribute('data-theme-mode', activeTheme.mode);
    root.setAttribute('data-theme-id', activeTheme.id);
  }, [activeTheme]);

  useEffect(() => {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(themeState));
  }, [themeState]);

  const selectTheme = (themeId) => {
    setThemeState((prev) => {
      const exists = themes.some((entry) => entry.id === themeId);
      if (!exists || prev.activeThemeId === themeId) return prev;
      return { ...prev, activeThemeId: themeId };
    });
  };

  const setTheme = (themeId) => {
    if (themeId === 'dark') {
      selectTheme('deep-slate');
      return;
    }
    if (themeId === 'light') {
      selectTheme('arctic-light');
      return;
    }
    selectTheme(themeId);
  };

  const toggleTheme = () => {
    const darkFallback = themes.find((entry) => entry.mode === 'dark');
    const lightFallback = themes.find((entry) => entry.mode === 'light');
    setTheme(activeTheme.mode === 'dark' ? lightFallback?.id : darkFallback?.id);
  };

  const createCustomTheme = (themeInput) => {
    const newTheme = buildCustomTheme(themeInput);
    setThemeState((prev) => ({
      activeThemeId: newTheme.id,
      customThemes: [...prev.customThemes, {
        id: newTheme.id,
        name: newTheme.name,
        mode: newTheme.mode,
        bgStart: newTheme.colors.bgStart,
        bgMid: newTheme.colors.bgMid,
        bgEnd: newTheme.colors.bgEnd,
        accent: newTheme.colors.accent,
      }],
    }));
  };

  const deleteCustomTheme = (themeId) => {
    setThemeState((prev) => {
      const filtered = prev.customThemes.filter((entry) => entry.id !== themeId);
      const fallbackTheme = presetThemes[0];
      const nextActiveId = prev.activeThemeId === themeId ? fallbackTheme.id : prev.activeThemeId;
      return {
        activeThemeId: nextActiveId,
        customThemes: filtered,
      };
    });
  };

  const value = {
    theme: activeTheme?.id || DEFAULT_THEME_ID,
    activeThemeId: activeTheme?.id || DEFAULT_THEME_ID,
    activeTheme,
    themes,
    presetThemes,
    customThemes: themes.filter((entry) => entry.kind === 'custom'),
    setTheme,
    selectTheme,
    toggleTheme,
    isDark: activeTheme?.mode === 'dark',
    createCustomTheme,
    deleteCustomTheme,
  };

  return (
    <ThemeContext.Provider value={value}>
      {children}
    </ThemeContext.Provider>
  );
}

export function useTheme() {
  const context = useContext(ThemeContext);
  if (!context) {
    throw new Error('useTheme must be used within a ThemeProvider');
  }
  return context;
}

export default ThemeContext;

