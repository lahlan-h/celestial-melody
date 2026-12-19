import { createContext, ReactNode, useContext, useEffect, useState } from "react";

export interface ColorScheme {
  bg: string;
  surface: string;
  text: string;
  textMuted: string;
  border: string;
  primary: string;
  success: string;
  warning: string;
  danger: string;
  shadow: string;
  gradients: {
    background: [string, string];
    surface: [string, string];
    primary: [string, string];
    success: [string, string];
    warning: [string, string];
    danger: [string, string];
    muted: [string, string];
    empty: [string, string];
  };
  backgrounds: {
    input: string;
    editInput: string;
  };
}

const lightColors: ColorScheme = {
  bg: "#F4F6F8",
  surface: "#FFFFFF",
  text: "#1B2430",
  textMuted: "#5B6675",
  border: "#DCE1E7",
  primary: "#add8e6",
  success: "#2E7D5B",
  warning: "#9A6200",
  danger: "#B4403A",
  shadow: "#000000",
  gradients: {
    background: ["#F4F6F8", "#E9EDF1"],
    surface: ["#FFFFFF", "#F4F6F8"],
    primary: ["#2F6F8F", "#29617C"],
    success: ["#2E7D5B", "#286D4F"],
    warning: ["#9A6200", "#865500"],
    danger: ["#B4403A", "#9D3832"],
    muted: ["#B6BEC8", "#8D97A3"],
    empty: ["#F4F6F8", "#E9EDF1"],
  },
  backgrounds: {
    input: "#FFFFFF",
    editInput: "#FFFFFF",
  },
};

const darkColors: ColorScheme = {
  bg: "#12151A",
  surface: "#1C2027",
  text: "#E8ECF1",
  textMuted: "#A0A8B4",
  border: "#2E343D",
  primary: "#add8e6",
  success: "#7CC9A2",
  warning: "#E0B36A",
  danger: "#E88A84",
  shadow: "#000000",
  gradients: {
    background: ["#12151A", "#1C2027"],
    surface: ["#1C2027", "#262B33"],
    primary: ["#2F6F8F", "#29617C"],
    success: ["#2E7D5B", "#286D4F"],
    warning: ["#9A6200", "#865500"],
    danger: ["#B4403A", "#9D3832"],
    muted: ["#2E343D", "#3A414C"],
    empty: ["#262B33", "#2E343D"],
  },
  backgrounds: {
    input: "#1C2027",
    editInput: "#262B33",
  },
};

const darkModeQuery = window.matchMedia("(prefers-color-scheme: dark)");
const CHOSEN_DARK_MODE_KEY = "isDarkMode";

interface ThemeContextType {
  isDarkMode: boolean;
  setIsDarkMode: (isDarkMode: boolean) => void;
  colors: ColorScheme;
}

/**
 * Supplies the colour scheme for light or dark mode. The phone's own mode is followed until one is chosen
 * on the settings page.
 */
export const ThemeProvider = ({ children }: { children: ReactNode }) => {
  const chosenDarkMode = localStorage.getItem(CHOSEN_DARK_MODE_KEY);
  const [isDarkMode, setDarkMode] = useState(
    chosenDarkMode === null ? darkModeQuery.matches : chosenDarkMode === "true",
  );
  const colors = isDarkMode ? darkColors : lightColors;

  const setIsDarkMode = (isDarkMode: boolean) => {
    localStorage.setItem(CHOSEN_DARK_MODE_KEY, String(isDarkMode));
    setDarkMode(isDarkMode);
  };

  // The device can change mode while the page is open
  useEffect(() => {
    const followDevice = () => {
      if (localStorage.getItem(CHOSEN_DARK_MODE_KEY) === null) setDarkMode(darkModeQuery.matches);
    };

    darkModeQuery.addEventListener("change", followDevice);
    return () => darkModeQuery.removeEventListener("change", followDevice);
  }, []);

  // <body> sits outside React, so the area behind the browser's bars is coloured by hand.
  useEffect(() => {
    document.body.style.backgroundColor = colors.bg;
    document.body.style.color = colors.text;
  }, [colors]);

  return (
    <ThemeContext.Provider value={{ isDarkMode, setIsDarkMode, colors }}>{children}</ThemeContext.Provider>
  );
};

const ThemeContext = createContext<undefined | ThemeContextType>(undefined);

const useTheme = () => {
  const context = useContext(ThemeContext);
  if (context === undefined) throw new Error("useTheme must be used within a ThemeProvider");
  return context;
};

export default useTheme;
