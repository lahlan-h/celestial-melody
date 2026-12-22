import { expect, test } from "vitest";

import { click, fakePhoneTheme, render } from "../test/setup";
import { CHOSEN_DARK_MODE_KEY, ThemeProvider, useTheme } from "./useTheme";

const Switch = () => {
  const { isDarkMode, setIsDarkMode } = useTheme();
  return <button onClick={() => setIsDarkMode(!isDarkMode)}>switch</button>;
};

const renderPage = () =>
  render(
    <ThemeProvider>
      <Switch />
    </ThemeProvider>,
  );

const shownTheme = () => document.documentElement.dataset.theme;

test.each([
  [true, "dark"],
  [false, "light"],
])("with nothing chosen the page follows the phone (dark: %s)", async (isDark, theme) => {
  fakePhoneTheme(isDark);
  await renderPage();
  expect(shownTheme()).toBe(theme);
  expect(localStorage.getItem(CHOSEN_DARK_MODE_KEY)).toBeNull();
});

test("a change of the phone's setting changes the open page at once", async () => {
  const changePhone = fakePhoneTheme(false);
  await renderPage();
  await changePhone(true);
  expect(shownTheme()).toBe("dark");
});

test("a theme that was chosen is kept, and the phone no longer changes it", async () => {
  const changePhone = fakePhoneTheme(false);
  await renderPage();
  await click("switch");
  expect(shownTheme()).toBe("dark");
  expect(localStorage.getItem("isDarkMode")).toBe("true");

  await changePhone(true);
  await changePhone(false);
  expect(shownTheme()).toBe("dark");
});

test.each([
  ["true", false, "dark"],
  ["false", true, "light"],
])("a stored choice of %s wins over the phone's setting", async (stored, isPhoneDark, theme) => {
  localStorage.setItem("isDarkMode", stored);
  fakePhoneTheme(isPhoneDark);
  await renderPage();
  expect(shownTheme()).toBe(theme);
});
