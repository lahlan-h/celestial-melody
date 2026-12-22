import type { ComponentType } from "react";

import type { OpenSheet } from "./router/history";

/** What a sheet is given: what it is about. */
export type SheetProps = Pick<OpenSheet, "details">;

const modules = import.meta.glob<{ default: ComponentType<SheetProps> }>("./pages/*/sheets/*.tsx", { eager: true });

const SHEETS = new Map(
  Object.entries(modules).map(([path, { default: Sheet }]) => [path.slice(path.lastIndexOf("/") + 1, -".tsx".length), Sheet]),
);

/** The sheet of a name, from whichever page keeps it. */
export const findSheet = (name: string): ComponentType<SheetProps> | undefined => SHEETS.get(name);
