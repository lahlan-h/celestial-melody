import { useId } from "react";

import styles from "./Input.module.css";

interface InputProps {
  type: "text" | "pin" | "password" | "search" | "time";
  /** Words on the left of the box. Without them the box centres what is typed. */
  label?: string;
  value: string;
  setValue: (value: string) => void;
  placeholder?: string;
  maxLength?: number;
  disabled?: boolean;
  /** Puts the cursor here when the page or dialog opens. Only for a page that has nothing else to do. */
  autoFocus?: boolean;
}

const PIN_LENGTH = 4;

/** One text box, made to sit inside a Group. A PIN box takes four digits and nothing else. */
const Input = ({
  type,
  label,
  value,
  setValue,
  placeholder,
  maxLength,
  disabled,
  autoFocus,
}: InputProps) => {
  const id = useId();
  const isPin = type === "pin";

  return (
    <div className={styles.row}>
      {label && (
        <label htmlFor={id} className={styles.label}>
          {label}
        </label>
      )}
      <input
        id={id}
        className={label ? styles.input : `${styles.input} ${styles.centred}`}
        type={isPin ? "password" : type}
        inputMode={isPin ? "numeric" : undefined}
        maxLength={isPin ? PIN_LENGTH : maxLength}
        value={value}
        placeholder={placeholder}
        aria-label={label ?? placeholder}
        onChange={(event) => setValue(isPin ? event.target.value.replace(/\D/g, "") : event.target.value)}
        autoCapitalize="none"
        // A password manager must not offer the home Wi-Fi's password as the PIN, or keep either
        autoComplete={type === "password" || isPin ? "new-password" : "off"}
        autoCorrect="off"
        spellCheck={false}
        enterKeyHint={type === "search" ? "search" : "go"}
        disabled={disabled}
        autoFocus={autoFocus}
      />
    </div>
  );
};

export default Input;
