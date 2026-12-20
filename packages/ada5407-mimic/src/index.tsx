import { render } from "ink";

import App from "./App";

import { createFrame } from "@celestial-melody/display";
import type { Frame, Display } from "@celestial-melody/display";

class Matrix implements Display {
  private ink = render(<App frame={createFrame()} />);

  show(frame: Frame) {
    this.ink.rerender(<App frame={frame} />);
  }
}

export default Matrix;
