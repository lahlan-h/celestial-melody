import styles from "./Field.module.css";

export interface FieldProps {
  /** "digits" is for a whole number. */
  type: "text" | "digits" | "pin" | "password" | "search" | "time" | "date" | "datetime-local";
  label: string;
  value: string;
  setValue: (value: string) => void;
  /** Called when the box is left. */
  onLeave?: () => void;
  placeholder?: string;
  maxLength?: number;
  /** The last date that can be picked, "YYYY-MM-DD". */
  latest?: string;
  disabled?: boolean;
  /** It is a name that somebody else gave, so the keyboard must not begin it with a capital. */
  isExact?: boolean;
  /** Puts the cursor here when it is first shown. Only where there is nothing else to do. */
  autoFocus?: boolean;
}

const PIN_LENGTH = 4;

/** One box to type in, under its label. A PIN box takes four digits and nothing else. */
const Field = ({
  type,
  label,
  value,
  setValue,
  onLeave,
  placeholder,
  maxLength,
  latest,
  disabled,
  isExact = false,
  autoFocus,
}: FieldProps) => {
  const isPin = type === "pin";
  const isOfDigits = isPin || type === "digits";

  return (
    <label className={styles.field}>
      {label}
      <input
        className={isPin ? `${styles.box} ${styles.pin}` : styles.box}
        type={isPin ? "password" : isOfDigits ? "text" : type}
        inputMode={isOfDigits ? "numeric" : undefined}
        maxLength={isPin ? PIN_LENGTH : maxLength}
        max={latest}
        value={value}
        placeholder={placeholder}
        onChange={(event) => setValue(isOfDigits ? event.target.value.replace(/\D/g, "") : event.target.value)}
        onBlur={onLeave}
        autoCapitalize={type === "text" && !isExact ? "sentences" : "none"}
        // A password manager must not offer the home Wi-Fi's password as the PIN, or keep either
        autoComplete={type === "password" || isPin ? "new-password" : "off"}
        autoCorrect="off"
        spellCheck={false}
        enterKeyHint={type === "search" ? "search" : "go"}
        disabled={disabled}
        autoFocus={autoFocus}
      />
    </label>
  );
};

export default Field;
