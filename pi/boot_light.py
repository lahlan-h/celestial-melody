#!/usr/bin/env python3
"""Lights one row of the LED panel as soon as the Pi has power.

The panel goes on showing the last row it was sent without being refreshed, so this sends one row of the
logo and exits. The row stays lit while the Pi boots and Docker starts celestial-melody, whose startup
animation opens out from that same row (packages/display/src/startup-animation.ts).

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
UPPER_HALF_COLOR_PINS = (5, 13, 6)
LOWER_HALF_RED_PIN = 12
LOWER_HALF_GREEN_PIN = 16
LOWER_HALF_BLUE_PIN = 23

PANEL_PINS = (
    OUTPUT_ENABLE_PIN,
    CLOCK_PIN,
    LATCH_PIN,
    *ROW_ADDRESS_PINS,
    *UPPER_HALF_COLOR_PINS,
    LOWER_HALF_RED_PIN,
    LOWER_HALF_GREEN_PIN,
    LOWER_HALF_BLUE_PIN,
)

PANEL_WIDTH = 64

# Row 32 of the logo. It is the first row of the panel's lower half, which the panel reaches with every row
# address pin low and the lower half's colour pins. Only blue is lit: a row that is never switched off is
# far brighter than the same row in a refreshed picture, and blue is the gentlest of the three
BOOT_LIGHT_ROW = 32
BOOT_LIGHT_COLUMNS = (20, 21, 22, 36, 37, 38, 39, 40, 41, 46, 47)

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


def make_output(gpio_memory, pin):
    register = FUNCTION_SELECT_REGISTER + (pin // PINS_PER_FUNCTION_SELECT_REGISTER) * REGISTER_BYTES
    shift = (pin % PINS_PER_FUNCTION_SELECT_REGISTER) * FUNCTION_SELECT_BITS_PER_PIN

    other_pins = read_register(gpio_memory, register) & ~(0b111 << shift)
    write_register(gpio_memory, register, other_pins | (FUNCTION_OUTPUT << shift))


def pulse(gpio_memory, pin):
    set_high(gpio_memory, pin)
    set_low(gpio_memory, pin)


def light_boot_row(gpio_memory):
    """Clocks the boot light's row into the panel, latches it and switches the panel's output on."""
    # Output enable is high for off. It is set before the pin is made an output, so the panel never flashes
    # whatever it powered up holding
    set_high(gpio_memory, OUTPUT_ENABLE_PIN)

    for pin in PANEL_PINS:
        make_output(gpio_memory, pin)
        if pin != OUTPUT_ENABLE_PIN:
            set_low(gpio_memory, pin)

    for column in range(PANEL_WIDTH):
        if column in BOOT_LIGHT_COLUMNS:
            set_high(gpio_memory, LOWER_HALF_BLUE_PIN)
        else:
            set_low(gpio_memory, LOWER_HALF_BLUE_PIN)

        pulse(gpio_memory, CLOCK_PIN)

    pulse(gpio_memory, LATCH_PIN)
    set_low(gpio_memory, OUTPUT_ENABLE_PIN)


if __name__ == "__main__":
    light_boot_row(open_gpio_memory())
