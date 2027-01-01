import { isIos } from "../isIos";
import DateMenus from "./DateMenus";
import Field from "./Field";

/** The display knows none before it. */
export const FIRST_YEAR = "1900";

interface DateBoxProps {
  label: string;
  /** "YYYY-MM-DD", or empty while none is set. */
  value: string;
  setValue: (value: string) => void;
  /** Called as well when a date was chosen that is whole, which a keyboard cannot say. */
  onWhole?: (value: string) => void;
  onLeave?: () => void;
  /** The last date there can be, the display's today. */
  latest?: string;
}

/** A date in a form, as the phone asks for one best. As a setting of its own it is a DateField. */
const DateBox = ({ label, value, setValue, onWhole, onLeave, latest }: DateBoxProps) =>
  isIos() ? (
    <DateMenus
      label={label}
      value={value}
      setValue={(chosen) => {
        setValue(chosen);
        onWhole?.(chosen);
      }}
      firstYear={Number(FIRST_YEAR)}
      lastYear={latest ? Number(latest.slice(0, 4)) : new Date().getFullYear()}
    />
  ) : (
    <Field type="date" label={label} latest={latest} value={value} setValue={setValue} onLeave={onLeave} />
  );

export default DateBox;
