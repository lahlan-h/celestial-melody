import { Box, Text } from "ink";

import { WIDTH, HEIGHT, getPixel, toHexColor } from "@celestial-melody/display";
import type { Frame } from "@celestial-melody/display";

interface AppProps {
  frame: Frame;
}

const App = ({ frame }: AppProps) => {
  const rows = [];

  for (let y = 0; y < HEIGHT; y += 2) {
    const pixels = [];

    for (let x = 0; x < WIDTH; x++) {
      const topColor = getPixel(frame, x, y);
      const bottomColor = getPixel(frame, x, y + 1);

      pixels.push(
        <Text key={x} color={toHexColor(topColor)} backgroundColor={toHexColor(bottomColor)}>
          ▀
        </Text>,
      );
    }

    rows.push(<Text key={y}>{pixels}</Text>);
  }

  return <Box flexDirection="column">{rows}</Box>;
};

export default App;
