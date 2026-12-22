/** Whether the owner has asked their phone for less motion. Every animation asks before it starts. */
export const prefersReducedMotion = (): boolean => window.matchMedia("(prefers-reduced-motion: reduce)").matches;

