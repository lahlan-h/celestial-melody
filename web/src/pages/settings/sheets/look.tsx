import SelectRow, { type Choice } from "../../../components/SelectRow";
import Sheet from "../../../components/Sheet";
import { useTheme, type ThemeChoice } from "../../../theme/useTheme";

const THEMES: readonly Choice<ThemeChoice>[] = [
  { value: "auto", name: "Like your phone" },
  { value: "light", name: "Light" },
  { value: "dark", name: "Dark" },
];

/** The colours of the dashboard, on this phone. */
const Look = () => {
  const { choice, setChoice } = useTheme();

  return (
    <Sheet title="Light or dark">
      <SelectRow name="This page is" note="On this phone only" choices={THEMES} value={choice} setValue={setChoice} />
    </Sheet>
  );
};

export default Look;
