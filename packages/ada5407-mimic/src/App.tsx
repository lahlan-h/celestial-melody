import { Box, Text } from "ink";

import { WIDTH, HEIGHT } from "@celestial-melody/display";
import type { Frame } from "@celestial-melody/display";

interface AppProps {
  frame: Frame;
  brightness: number;
}

const toHexColor = (pixel: number): string => {
  return "#" + pixel.toString(16).padStart(6, "0");
};

const App = ({ frame, brightness }: AppProps) => {
  const rows = [];

  for (let y = 0; y < HEIGHT; y += 2) {
    const pixels = [];

    for (let x = 0; x < WIDTH; x++) {
      const topColor = frame[y * WIDTH + x];
      const bottomColor = frame[(y + 1) * WIDTH + x];

      pixels.push(
        <Text key={x} color={toHexColor(topColor)} backgroundColor={toHexColor(bottomColor)}>
          ▀
        </Text>,
      );
    }

    rows.push(<Text key={y}>{pixels}</Text>);
  }

  return (
    <Box flexDirection="row">
      <Box flexDirection="column">{rows}</Box>
      <Box
        borderStyle="single"
        borderTop={false}
        borderRight={false}
        borderBottom={false}
        paddingLeft={2}
        marginLeft={2}
      >
        <Text>Brightness: {brightness}</Text>
      </Box>
    </Box>
  );
};

export default App;
