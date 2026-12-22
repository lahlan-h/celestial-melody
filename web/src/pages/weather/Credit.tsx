import type { Weather } from "../../api/types";
import Note from "../../components/Note";
import { describeAge } from "./describeWeather";
import styles from "./Weather.module.css";

interface CreditProps {
  report: Weather;
  isTwentyFourHour: boolean;
  now: number;
}

/** When the forecast came, and whose it is, which its licence asks for. */
const Credit = ({ report, isTwentyFourHour, now }: CreditProps) => (
  <Note isSmall>
    {describeAge(report, isTwentyFourHour, now)}{" "}
    <a className={styles.credit} href="https://open-meteo.com/" target="_blank" rel="noreferrer">
      Weather data by Open-Meteo.com
    </a>
  </Note>
);

export default Credit;
