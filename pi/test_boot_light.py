"""Runs the boot light against a stand-in for the Pi's GPIO registers and the panel's shift registers."""

import re
import struct
import unittest
from pathlib import Path

import boot_light

DISPLAY_SOURCE = Path(__file__).parent.parent / "packages" / "display" / "src"


class PanelMimic:
    """Takes the register writes the Pi's GPIO memory would, and shifts and latches a row like the panel."""

    def __init__(self):
        self.function_selects = {}
        self.levels = 0
        self.shifted_columns = []
        self.latched_columns = None
        self.was_lit_before_latch = False

    def __getitem__(self, register_bytes):
        return struct.pack("<I", self.function_selects.get(register_bytes.start, 0))

    def __setitem__(self, register_bytes, packed_value):
        register = register_bytes.start
        (value,) = struct.unpack("<I", packed_value)

        if register == boot_light.SET_HIGH_REGISTER:
            self.set_levels(self.levels | value)
        elif register == boot_light.SET_LOW_REGISTER:
            self.set_levels(self.levels & ~value)
        else:
            self.function_selects[register] = value

    def is_high(self, pin, levels=None):
        return bool((self.levels if levels is None else levels) >> pin & 1)

    def is_output(self, pin):
        register = (pin // 10) * 4
        return self.function_selects.get(register, 0) >> (pin % 10) * 3 & 0b111 == 0b001

    def is_lit(self):
        output_enable = boot_light.OUTPUT_ENABLE_PIN
        return self.is_output(output_enable) and not self.is_high(output_enable)

    def set_levels(self, levels):
        rose = lambda pin: self.is_high(pin, levels) and not self.is_high(pin)

        if rose(boot_light.CLOCK_PIN):
            self.shifted_columns.append(self.is_high(boot_light.LOWER_HALF_BLUE_PIN))
        if rose(boot_light.LATCH_PIN):
            self.latched_columns = list(self.shifted_columns)

        self.levels = levels

        if self.is_lit() and self.latched_columns is None:
            self.was_lit_before_latch = True


class BootLightTest(unittest.TestCase):
    def setUp(self):
        self.panel = PanelMimic()
        boot_light.light_boot_row(self.panel)

    def test_latches_the_boot_light_columns(self):
        lit_columns = tuple(column for column, is_lit in enumerate(self.panel.latched_columns) if is_lit)

        self.assertEqual(len(self.panel.latched_columns), boot_light.PANEL_WIDTH)
        self.assertEqual(lit_columns, boot_light.BOOT_LIGHT_COLUMNS)

    def test_leaves_the_row_lit(self):
        self.assertTrue(self.panel.is_lit())

    def test_stays_dark_until_the_row_is_latched(self):
        self.assertFalse(self.panel.was_lit_before_latch)

    def test_selects_the_first_row_with_only_blue_lit(self):
        for pin in boot_light.PANEL_PINS:
            self.assertTrue(self.panel.is_output(pin))

        dark_pins = (
            *boot_light.ROW_ADDRESS_PINS,
            *boot_light.UPPER_HALF_COLOR_PINS,
            boot_light.LOWER_HALF_RED_PIN,
            boot_light.LOWER_HALF_GREEN_PIN,
        )
        for pin in dark_pins:
            self.assertFalse(self.panel.is_high(pin))

    def test_matches_the_row_the_startup_animation_opens_from(self):
        logo = (DISPLAY_SOURCE / "logo.ts").read_text()
        animation = (DISPLAY_SOURCE / "startup-animation.ts").read_text()
        logo_rows = re.findall(r'^  "([.#a-z]{64})",$', logo, re.MULTILINE)
        (boot_light_row,) = re.findall(r"^export const BOOT_LIGHT_ROW = (\d+);$", animation, re.MULTILINE)

        self.assertEqual(int(boot_light_row), boot_light.BOOT_LIGHT_ROW)

        planet_columns = tuple(
            column for column, symbol in enumerate(logo_rows[boot_light.BOOT_LIGHT_ROW]) if symbol == "#"
        )
        self.assertEqual(planet_columns, boot_light.BOOT_LIGHT_COLUMNS)


if __name__ == "__main__":
    unittest.main()
