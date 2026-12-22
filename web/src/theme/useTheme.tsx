import { createContext, useContext, useEffect, useLayoutEffect, useState } from "react";
import type { ReactNode } from "react";

// v0.2.3's name for it, so that a phone that chose there keeps its choice
export const CHOSEN_DARK_MODE_KEY = "isDarkMode";

interface Theme {
  isDarkMode: boolean;
  setIsDarkMode: (isDarkMode: boolean) => void;
}

const ThemeContext = createContext<Theme | null>(null);

const phonePrefersDark = () => window.matchMedia("(prefers-color-scheme: dark)");

// A browser that blocks storage throws from every use of it. The page then follows the phone.
const readChoice = (): boolean | null => {
  try {
    const choice = localStorage.getItem(CHOSEN_DARK_MODE_KEY);
    return choice === null ? null : choice === "true";
  } catch {
    return null;
  }
};

const keepChoice = (isDarkMode: boolean) => {
  try {
    localStorage.setItem(CHOSEN_DARK_MODE_KEY, String(isDarkMode));
  } catch {
    // The choice still holds until the page is closed
  }
};

/**
 * Colours the page light or dark. The phone's own setting is followed until one is chosen in Settings.
 */
export const ThemeProvider = ({ children }: { children: ReactNode }) => {
  const [choice, setChoice] = useState(readChoice);
  const [isPhoneDark, setIsPhoneDark] = useState(() => phonePrefersDark().matches);
  const isDarkMode = choice ?? isPhoneDark;

  // The phone can change its setting while the page is open
  useEffect(() => {
    const query = phonePrefersDark();
    const follow = () => setIsPhoneDark(query.matches);
    query.addEventListener("change", follow);
    return () => query.removeEventListener("change", follow);
  }, []);

  // Before the browser paints, so that the page never shows the other palette first
  useLayoutEffect(() => {
    const root = document.documentElement;
    root.dataset.theme = isDarkMode ? "dark" : "light";
    // Browsers that colour their own bars take the colour from here
    const background = getComputedStyle(root).getPropertyValue("--bg").trim();
    if (background) document.querySelector('meta[name="theme-color"]')?.setAttribute("content", background);
  }, [isDarkMode]);

  const setIsDarkMode = (chosen: boolean) => {
    keepChoice(chosen);
    setChoice(chosen);
  };

  return <ThemeContext.Provider value={{ isDarkMode, setIsDarkMode }}>{children}</ThemeContext.Provider>;
};

export const useTheme = (): Theme => {
  const theme = useContext(ThemeContext);
  if (theme === null) throw new Error("useTheme must be used within a ThemeProvider");
  return theme;
};
