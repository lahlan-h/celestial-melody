import { ICONS, type IconName } from "../theme/icons";
import { useTheme } from "../theme/useTheme";

interface ThemedIconProps {
  name: IconName;
  size: number;
  /** Left out when the words beside it already say what it is. */
  alt?: string;
}

/** One of the owner's icons, in the variant for the current theme. */
const ThemedIcon = ({ name, size, alt = "" }: ThemedIconProps) => {
  const { isDarkMode } = useTheme();
  const icon = ICONS[name];
  return <img src={isDarkMode ? icon.dark : icon.light} alt={alt} width={size} height={size} />;
};

export default ThemedIcon;
