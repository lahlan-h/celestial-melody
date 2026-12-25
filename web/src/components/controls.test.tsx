import { act, useState } from "react";
import { beforeEach, expect, test, vi } from "vitest";

import { isIos } from "../isIos";
import { render } from "../test/setup";
import DateField from "./DateField";
import Field from "./Field";
import MoonSlider from "./MoonSlider";
import PictureButton from "./PictureButton";
import SelectRow from "./SelectRow";
import SwitchRow from "./SwitchRow";
import Word from "./Word";

vi.mock("../isIos", () => ({ isIos: vi.fn() }));
beforeEach(() => void vi.mocked(isIos).mockReturnValue(false));

const find = <T extends HTMLElement = HTMLElement>(selector: string) => document.querySelector<T>(selector)!;

/** Sets a box as a person would: React listens for the browser's own setter. */
const enter = (box: HTMLInputElement, value: string) =>
  act(async () => {
    Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, "value")!.set!.call(box, value);
    box.dispatchEvent(new Event("input", { bubbles: true }));
  });

const dispatch = (target: Element, event: Event) => act(async () => void target.dispatchEvent(event));
const leave = (box: Element) => dispatch(box, new FocusEvent("focusout", { bubbles: true }));

test("a switch says what it is and asks for the other state", async () => {
  const setIsOn = vi.fn();
  await render(<SwitchRow name="Show trails" isOn={false} setIsOn={setIsOn} />);
  const control = find("button");
  expect([control.getAttribute("role"), control.getAttribute("aria-checked")]).toEqual(["switch", "false"]);
  expect(control.getAttribute("aria-label")).toBe("Show trails");
  await act(async () => control.click());
  expect(setIsOn).toHaveBeenCalledExactlyOnceWith(true);
});

test("the Moon is told of every step but saved only once it is let go", async () => {
  const setValue = vi.fn();
  const onDrag = vi.fn();
  await render(<MoonSlider label="Brightness" value={60} setValue={setValue} onDrag={onDrag} />);
  const range = find<HTMLInputElement>("input");
  await enter(range, "61");
  await enter(range, "62");
  expect(onDrag.mock.calls).toEqual([[61], [62]]);
  expect(setValue).not.toHaveBeenCalled();
  expect(document.body.textContent).toContain("62%");

  await dispatch(range, new KeyboardEvent("keyup", { key: "ArrowRight", bubbles: true }));
  await leave(range);
  expect(setValue).toHaveBeenCalledExactlyOnceWith(62);
});

test("a choice gives back the value itself, a number too", async () => {
  const setValue = vi.fn<(value: number) => void>();
  const choices = [{ value: 0, name: "Never" }, { value: 5, name: "After 5 photos" }];
  await render(<SelectRow name="Between photos" choices={choices} value={0} setValue={setValue} />);
  const list = find<HTMLSelectElement>("select");
  list.selectedIndex = 1;
  await dispatch(list, new Event("change", { bubbles: true }));
  expect(setValue).toHaveBeenCalledExactlyOnceWith(5);
});

test("a picture that is chosen already can be tapped again", async () => {
  const action = vi.fn();
  await render(<PictureButton shape="screen" name="Planets" src="planets.png" isChosen action={action} />);
  expect(find("button").getAttribute("aria-pressed")).toBe("true");
  await act(async () => find("button").click());
  expect(action).toHaveBeenCalledOnce();
});

test("a word opens with a tap and with both keys of a button", async () => {
  const action = vi.fn();
  await render(<h1>Off at <Word action={action} stop=".">10:30 pm</Word></h1>);
  const word = find("[role=button]");
  expect(document.body.textContent).toBe("Off at 10:30 pm.");
  await act(async () => word.click());
  await dispatch(word, new KeyboardEvent("keydown", { key: "Enter", bubbles: true }));
  await dispatch(word, new KeyboardEvent("keydown", { key: " ", bubbles: true }));
  await dispatch(word, new KeyboardEvent("keydown", { key: "Tab", bubbles: true }));
  expect(action).toHaveBeenCalledTimes(3);
});

test("a PIN box takes digits and nothing else", async () => {
  const PinBox = () => {
    const [pin, setPin] = useState("");
    return <Field type="pin" label="PIN" value={pin} setValue={setPin} />;
  };
  await render(<PinBox />);
  await enter(find<HTMLInputElement>("input"), "1a2 3");
  expect(find<HTMLInputElement>("input").value).toBe("123");
});

test("a date is kept once its box is left, and only when it changed", async () => {
  const setDate = vi.fn();
  await render(<DateField label="Birthday" date="2024-03-08" setDate={setDate} />);
  const box = find<HTMLInputElement>("input");
  await leave(box);
  await enter(box, "2024-03-09");
  expect(setDate).not.toHaveBeenCalled();
  await leave(box);
  expect(setDate).toHaveBeenCalledExactlyOnceWith("2024-03-09");

  await act(async () => find("button[aria-label='Clear birthday']").click());
  expect(setDate).toHaveBeenLastCalledWith(null);
});

test("a date there cannot be stays to be put right, with the reason beside it", async () => {
  const setDate = vi.fn();
  await render(<DateField label="Birthday" date={null} latest="2024-03-09" setDate={setDate} />);
  const box = find<HTMLInputElement>("input");
  const problem = () => find("[role=alert]").textContent;
  await enter(box, "2024-03-10");
  await leave(box);
  expect([box.value, problem()]).toEqual(["2024-03-10", "The birthday can't be in the future."]);
  await enter(box, "0024-03-09");
  expect(problem()).toBe("");
  await leave(box);
  expect([box.value, problem()]).toEqual(["0024-03-09", "Choose a year from 1900 on."]);
  expect(setDate).not.toHaveBeenCalled();

  await enter(box, "2024-03-09");
  await leave(box);
  expect(setDate).toHaveBeenCalledExactlyOnceWith("2024-03-09");
});

/** Shows a birthday on an iPhone, which remembers the date that it is given as the settings do. */
const renderOnIphone = async (firstDate: string | null) => {
  vi.mocked(isIos).mockReturnValue(true);
  const setDate = vi.fn<(date: string | null) => void>();
  const Birthday = () => {
    const [date, setKeptDate] = useState(firstDate);
    setDate.mockImplementation(setKeptDate);
    return <DateField label="Birthday" date={date} latest="2024-03-09" setDate={setDate} />;
  };
  await render(<Birthday />);
  return setDate;
};

const menu = (part: string) => find<HTMLSelectElement>(`select[aria-label=${part}]`);
const shownDate = () => ["Day", "Month", "Year"].map((part) => menu(part).selectedOptions[0]!.text);
const choose = (part: string, name: string) => {
  const list = menu(part);
  const index = [...list.options].findIndex((option) => option.text === name);
  if (index < 0) throw new Error(`${part} does not offer ${name}`);
  list.selectedIndex = index;
  return dispatch(list, new Event("change", { bubbles: true }));
};

test("an iPhone sets a whole date in one pass, and keeps nothing before its last part", async () => {
  const setDate = await renderOnIphone(null);
  expect(document.querySelector("input")).toBeNull();
  expect(shownDate()).toEqual(["Day", "Month", "Year"]);
  await choose("Day", "8");
  await choose("Month", "December");
  expect(shownDate()).toEqual(["8", "December", "Year"]);
  expect(setDate).not.toHaveBeenCalled();
  await choose("Year", "1990");
  expect(setDate).toHaveBeenCalledExactlyOnceWith("1990-12-08");
  expect(shownDate()).toEqual(["8", "December", "1990"]);
});

test("an iPhone offers the years from the latest down to 1900", async () => {
  await renderOnIphone("2024-03-08");
  const years = [...menu("Year").options].map((option) => option.text);
  expect([years[0], years.at(-1), years.length]).toEqual(["2024", "1900", 125]);
});

test("an iPhone brings the day down to the last one of a shorter month", async () => {
  const setDate = await renderOnIphone("2023-01-31");
  expect(shownDate()).toEqual(["31", "January", "2023"]);
  await choose("Month", "February");
  expect(setDate).toHaveBeenCalledExactlyOnceWith("2023-02-28");
  expect(shownDate()).toEqual(["28", "February", "2023"]);
  expect(menu("Day").options).toHaveLength(28);
});

test("an iPhone offers 29 February until the year chosen has none", async () => {
  const setDate = await renderOnIphone(null);
  await choose("Month", "February");
  await choose("Day", "29");
  await choose("Year", "2023");
  expect(setDate).toHaveBeenCalledExactlyOnceWith("2023-02-28");
});

test("an iPhone refuses a date in the future and leaves it to be put right", async () => {
  const setDate = await renderOnIphone("2024-03-08");
  await choose("Day", "10");
  expect(shownDate()).toEqual(["10", "March", "2024"]);
  expect(find("[role=alert]").textContent).toBe("The birthday can't be in the future.");
  expect(setDate).not.toHaveBeenCalled();
  await choose("Day", "9");
  expect(find("[role=alert]").textContent).toBe("");
  expect(setDate).toHaveBeenCalledExactlyOnceWith("2024-03-09");
});

test("clearing a date on an iPhone empties all three menus", async () => {
  const setDate = await renderOnIphone("2024-03-08");
  await act(async () => find("button[aria-label='Clear birthday']").click());
  expect(setDate).toHaveBeenCalledExactlyOnceWith(null);
  expect(shownDate()).toEqual(["Day", "Month", "Year"]);
});

test("the browser's own date box stays everywhere but on iOS, and on iOS where a time is asked for", async () => {
  await render(<DateField label="Birthday" date="2024-03-08" setDate={() => {}} />);
  expect(find("input").getAttribute("type")).toBe("date");
  expect(document.querySelector("select")).toBeNull();

  document.body.replaceChildren();
  vi.mocked(isIos).mockReturnValue(true);
  await render(<DateField label="Pretended time" hasTime date={null} setDate={() => {}} />);
  expect(find("input").getAttribute("type")).toBe("datetime-local");
});

test("the keyboard gives the name of a Wi-Fi no capital of its own", async () => {
  await render(<Field type="text" label="Home Wi-Fi name" value="" setValue={() => {}} isExact />);
  expect(find("input").getAttribute("autocapitalize")).toBe("none");
});
