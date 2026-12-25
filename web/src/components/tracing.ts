// The outlines of the shapes that are drawn more than once, as SVG paths round 0, 0.

/** A star with four long points and four short ones between them. */
export const traceStar = (reach: number, waist = 0.24): string => {
  const points = Array.from({ length: 8 }, (_, point) => {
    const distance = point % 2 === 1 ? reach * waist * 1.5 : reach;
    const angle = (point * Math.PI) / 4;
    return `${(Math.sin(angle) * distance).toFixed(2)} ${(-Math.cos(angle) * distance).toFixed(2)}`;
  });
  return `M${points.join("L")}Z`;
};

/** The radius of every Moon that is drawn. */
export const MOON_RADIUS = 17;

/** The lit part of a Moon, from 0 for a sliver to 1 for a full one. Its right side is the lit one. */
export const traceMoon = (lit: number): string => {
  const radius = MOON_RADIUS;
  // Never quite dark: a new Moon could not be seen
  const bulge = 1 - 2 * Math.min(1, Math.max(0.012, lit));
  const sweep = bulge > 0 ? 0 : 1;
  return `M0 ${-radius}A${radius} ${radius} 0 0 1 0 ${radius}A${Math.abs(bulge) * radius} ${radius} 0 0 ${sweep} 0 ${-radius}Z`;
};
