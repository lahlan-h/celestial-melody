import "dotenv/config";

const { default: Matrix } =
  process.env.MATRIX_MIMIC === "true"
    ? await import("@celestial-melody/ada5407-mimic")
    : await import("@celestial-melody/ada5407");
