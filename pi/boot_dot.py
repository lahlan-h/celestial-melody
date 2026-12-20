#!/usr/bin/env python3
"""Blinks a blue dot in the top right corner of the LED panel while the Pi boots.

celestial-melody only starts once Docker has, most of a minute after the Pi gets power. Until then this
blinks the dot the app's own "starting" status draws (packages/display/src/status-indicators.ts), and the
app's startup animation opens on that same dot. It stops as soon as the app starts driving the panel.

A software update only replaces the Docker image, so nothing here changes once the Pi is set up.
"""

import mmap
import os
import struct
import time

# Pins of the Adafruit RGB Matrix Bonnet with its PWM jumper soldered ("adafruit-hat-pwm" in rpi-led-matrix)
OUTPUT_ENABLE_PIN = 18
CLOCK_PIN = 17
LATCH_PIN = 21
ROW_ADDRESS_PINS = (22, 26, 27, 20, 24)
UPPER_HALF_BLUE_PIN = 6
UNLIT_COLOR_PINS = (5, 13, 12, 16, 23)

PANEL_PINS = (
    OUTPUT_ENABLE_PIN,
    CLOCK_PIN,
    LATCH_PIN,
    *ROW_ADDRESS_PINS,
    UPPER_HALF_BLUE_PIN,
    *UNLIT_COLOR_PINS,
)

PANEL_WIDTH = 64

# The dot is three pixels square. Its rows are in the panel's upper half, so only that half's blue is lit
DOT_ROWS = (0, 1, 2)
DOT_COLUMNS = (61, 62, 63)

BLINK_SECONDS = 1

# The panel lights one row at a time. Each of the dot's rows is lit for this long, this often, which is
# about how long the app lights a row of full blue. Lit for longer the dot is brighter than the app's
REFRESH_SECONDS = 0.005
ROW_LIT_SECONDS = 0.0002

GPIO_MEMORY_DEVICE = "/dev/gpiomem"
GPIO_MEMORY_BYTES = 4096
GPIO_MEMORY_WAIT_SECONDS = 30

# The Pi's GPIO registers, each 32 bits wide with one bit per pin (or three, to select a pin's function)
FUNCTION_SELECT_REGISTER = 0x00
SET_HIGH_REGISTER = 0x1C
SET_LOW_REGISTER = 0x28
PINS_PER_FUNCTION_SELECT_REGISTER = 10
FUNCTION_SELECT_BITS_PER_PIN = 3
FUNCTION_OUTPUT = 0b001
# The app's matrix driver hands output enable to the Pi's pulse generator, which is the pin's fifth
# alternative function
FUNCTION_PULSE_GENERATOR = 0b010
REGISTER_BYTES = 4


def open_gpio_memory():
    """Maps the Pi's GPIO registers, waiting for them as this runs before the Pi has finished booting."""
    deadline = time.monotonic() + GPIO_MEMORY_WAIT_SECONDS

    while not os.path.exists(GPIO_MEMORY_DEVICE):
        if time.monotonic() > deadline:
            raise TimeoutError(f"{GPIO_MEMORY_DEVICE} did not appear")
        time.sleep(0.05)

    device = os.open(GPIO_MEMORY_DEVICE, os.O_RDWR | os.O_SYNC)
    return mmap.mmap(device, GPIO_MEMORY_BYTES, mmap.MAP_SHARED, mmap.PROT_READ | mmap.PROT_WRITE)


def write_register(gpio_memory, register, value):
    gpio_memory[register : register + REGISTER_BYTES] = struct.pack("<I", value)


def read_register(gpio_memory, register):
    return struct.unpack("<I", gpio_memory[register : register + REGISTER_BYTES])[0]


def set_high(gpio_memory, pin):
    write_register(gpio_memory, SET_HIGH_REGISTER, 1 << pin)


def set_low(gpio_memory, pin):
    write_register(gpio_memory, SET_LOW_REGISTER, 1 << pin)


def function_select_of(pin):
    """Returns the register that holds a pin's function, and how far into it the pin's three bits are."""
    register = FUNCTION_SELECT_REGISTER + (pin // PINS_PER_FUNCTION_SELECT_REGISTER) * REGISTER_BYTES
    shift = (pin % PINS_PER_FUNCTION_SELECT_REGISTER) * FUNCTION_SELECT_BITS_PER_PIN

    return register, shift


def make_output(gpio_memory, pin):
    register, shift = function_select_of(pin)

    other_pins = read_register(gpio_memory, register) & ~(0b111 << shift)
    write_register(gpio_memory, register, other_pins | (FUNCTION_OUTPUT << shift))


def app_is_driving_panel(gpio_memory):
    register, shift = function_select_of(OUTPUT_ENABLE_PIN)

    return read_register(gpio_memory, register) >> shift & 0b111 == FUNCTION_PULSE_GENERATOR


def pulse(gpio_memory, pin):
    set_high(gpio_memory, pin)
    set_low(gpio_memory, pin)


def wait_precisely(seconds):
    """Waits without sleeping. A sleep this short overruns, and the row it was timing would flash."""
    deadline = time.monotonic() + seconds

    while time.monotonic() < deadline:
        pass


def load_dot_columns(gpio_memory):
    """Clocks the dot's columns into the panel and latches them, with the panel's output off."""
    # Output enable is high for off. It is set before the pin is made an output, so the panel never flashes
    # whatever it powered up holding
    set_high(gpio_memory, OUTPUT_ENABLE_PIN)

    for pin in PANEL_PINS:
        make_output(gpio_memory, pin)
        if pin != OUTPUT_ENABLE_PIN:
            set_low(gpio_memory, pin)

    for column in range(PANEL_WIDTH):
        if column in DOT_COLUMNS:
            set_high(gpio_memory, UPPER_HALF_BLUE_PIN)
        else:
            set_low(gpio_memory, UPPER_HALF_BLUE_PIN)

        pulse(gpio_memory, CLOCK_PIN)

    pulse(gpio_memory, LATCH_PIN)


def select_row(gpio_memory, row):
    for address_bit, pin in enumerate(ROW_ADDRESS_PINS):
        if row >> address_bit & 1:
            set_high(gpio_memory, pin)
        else:
            set_low(gpio_memory, pin)


def refresh_dot(gpio_memory):
    """Lights each of the dot's rows in turn. Every row holds the same latched columns."""
    for row in DOT_ROWS:
        select_row(gpio_memory, row)
        set_low(gpio_memory, OUTPUT_ENABLE_PIN)
        wait_precisely(ROW_LIT_SECONDS)
        set_high(gpio_memory, OUTPUT_ENABLE_PIN)

    time.sleep(REFRESH_SECONDS - len(DOT_ROWS) * ROW_LIT_SECONDS)


def blink_dot(gpio_memory):
    """Blinks the dot until the app starts driving the panel, and from then on leaves the panel alone."""
    if app_is_driving_panel(gpio_memory):
        return

    load_dot_columns(gpio_memory)
    started_at = time.monotonic()

    while not app_is_driving_panel(gpio_memory):
        is_lit = int((time.monotonic() - started_at) / BLINK_SECONDS) % 2 == 0

        if is_lit:
            refresh_dot(gpio_memory)
        else:
            time.sleep(REFRESH_SECONDS)


if __name__ == "__main__":
    blink_dot(open_gpio_memory())
