import { expect, test } from "vitest";

import { click, fakePhoneTheme, render } from "../test/setup";
import { CHOSEN_DARK_MODE_KEY, ThemeProvider, useTheme } from "./useTheme";

const Switch = () => {
  const { choice, setChoice } = useTheme();
  return (
    <>
      <p>{choice}</p>
      <button onClick={() => setChoice("dark")}>always dark</button>
      <button onClick={() => setChoice("auto")}>like the phone</button>
    </>
  );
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
  await click("always dark");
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

test("a choice can be taken back, and the phone is followed again", async () => {
  localStorage.setItem("isDarkMode", "true");
  fakePhoneTheme(false);
  await renderPage();
  expect(document.querySelector("p")!.textContent).toBe("dark");
  await click("like the phone");
  expect(shownTheme()).toBe("light");
  expect(localStorage.getItem("isDarkMode")).toBeNull();
});
