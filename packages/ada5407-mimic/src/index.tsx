import { render } from "ink";

import App from "./App";

import { WIDTH, HEIGHT } from "@celestial-melody/display";
import type { Frame, Display } from "@celestial-melody/display";

class Matrix implements Display {
  private frame: Frame = new Array(WIDTH * HEIGHT).fill(0x000000);
  private brightness = 100;
  private ink = render(this.view());

  show(frame: Frame) {
    this.frame = frame;
    this.redraw();
  }

  setBrightness(percent: number): void {
    this.brightness = percent;
    this.redraw();
  }

  getFrame(): Frame {
    return this.frame;
  }

  private view() {
    return <App frame={this.frame} brightness={this.brightness} />;
  }

  private redraw() {
    this.ink.rerender(this.view());
  }
}

export default Matrix;
