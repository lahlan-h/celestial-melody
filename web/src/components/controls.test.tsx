import { act, useState } from "react";
import { expect, test, vi } from "vitest";

import { render } from "../test/setup";
import DateField from "./DateField";
import Field from "./Field";
import MoonSlider from "./MoonSlider";
import PictureButton from "./PictureButton";
import SelectRow from "./SelectRow";
import SwitchRow from "./SwitchRow";
import Word from "./Word";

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

test("the keyboard gives the name of a Wi-Fi no capital of its own", async () => {
  await render(<Field type="text" label="Home Wi-Fi name" value="" setValue={() => {}} isExact />);
  expect(find("input").getAttribute("autocapitalize")).toBe("none");
});
