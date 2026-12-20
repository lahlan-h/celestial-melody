"""Runs the boot dot against a stand-in for the Pi's GPIO registers and the panel's shift registers."""

import re
import struct
import unittest
from pathlib import Path
from unittest import mock

import boot_dot

STATUS_INDICATORS_SOURCE = (
    Path(__file__).parent.parent / "packages" / "display" / "src" / "status-indicators.ts"
)

OUTPUT_ENABLE_FUNCTION_SELECT_REGISTER, OUTPUT_ENABLE_FUNCTION_SELECT_SHIFT = boot_dot.function_select_of(
    boot_dot.OUTPUT_ENABLE_PIN
)


class Clock:
    """Stands in for the time module. Asking the time takes a little of it, so a wait without sleep ends."""

    READ_SECONDS = 0.00001

    def __init__(self, panel):
        self.now = 0
        self.panel = panel

    def monotonic(self):
        self.now += self.READ_SECONDS
        return self.now

    def sleep(self, seconds):
        self.panel.was_lit_during_sleep |= self.panel.is_lit()
        self.now += seconds


class PanelMimic:
    """Takes the register writes the Pi's GPIO memory would, and shifts, latches and lights rows like the
    panel. The app takes the panel over at app_starts_at, if that is given."""

    def __init__(self, app_starts_at=None):
        self.clock = Clock(self)
        self.app_starts_at = app_starts_at
        self.function_selects = {}
        self.levels = 0
        self.shifted_columns = []
        self.latched_columns = None
        self.lit_pixels = set()
        self.lit_at = []
        self.was_lit_before_latch = False
        self.was_lit_during_sleep = False
        self.was_lit_in_another_color = False
        self.write_count = 0

    def app_has_started(self):
        return self.app_starts_at is not None and self.clock.now >= self.app_starts_at

    def __getitem__(self, register_bytes):
        function_selects = self.function_selects.get(register_bytes.start, 0)

        if self.app_has_started() and register_bytes.start == OUTPUT_ENABLE_FUNCTION_SELECT_REGISTER:
            other_pins = function_selects & ~(0b111 << OUTPUT_ENABLE_FUNCTION_SELECT_SHIFT)
            pulse_generator = boot_dot.FUNCTION_PULSE_GENERATOR << OUTPUT_ENABLE_FUNCTION_SELECT_SHIFT
            function_selects = other_pins | pulse_generator

        return struct.pack("<I", function_selects)

    def __setitem__(self, register_bytes, packed_value):
        register = register_bytes.start
        (value,) = struct.unpack("<I", packed_value)

        self.write_count += 1

        if register == boot_dot.SET_HIGH_REGISTER:
            self.set_levels(self.levels | value)
        elif register == boot_dot.SET_LOW_REGISTER:
            self.set_levels(self.levels & ~value)
        else:
            self.function_selects[register] = value

    def is_high(self, pin, levels=None):
        return bool((self.levels if levels is None else levels) >> pin & 1)

    def is_output(self, pin):
        register, shift = boot_dot.function_select_of(pin)
        return self.function_selects.get(register, 0) >> shift & 0b111 == boot_dot.FUNCTION_OUTPUT

    def is_lit(self):
        output_enable = boot_dot.OUTPUT_ENABLE_PIN
        return self.is_output(output_enable) and not self.is_high(output_enable)

    def selected_row(self):
        return sum(self.is_high(pin) << bit for bit, pin in enumerate(boot_dot.ROW_ADDRESS_PINS))

    def set_levels(self, levels):
        rose = lambda pin: self.is_high(pin, levels) and not self.is_high(pin)

        if rose(boot_dot.CLOCK_PIN):
            self.shifted_columns.append(self.is_high(boot_dot.UPPER_HALF_BLUE_PIN))
            self.was_lit_in_another_color |= any(self.is_high(pin) for pin in boot_dot.UNLIT_COLOR_PINS)
        if rose(boot_dot.LATCH_PIN):
            self.latched_columns = list(self.shifted_columns)

        self.levels = levels

        if not self.is_lit():
            return

        if self.latched_columns is None:
            self.was_lit_before_latch = True
            return

        self.lit_at.append(self.clock.now)
        self.lit_pixels |= {
            (column, self.selected_row()) for column, is_lit in enumerate(self.latched_columns) if is_lit
        }


def run_boot_dot(seconds, app_starts_at=None):
    """Runs the boot dot until the app starts, which without app_starts_at is after the given seconds."""
    panel = PanelMimic(seconds if app_starts_at is None else app_starts_at)

    with mock.patch.object(boot_dot, "time", panel.clock):
        boot_dot.blink_dot(panel)

    return panel


class BootDotTest(unittest.TestCase):
    def test_lights_the_three_by_three_pixels_in_the_top_right_corner(self):
        panel = run_boot_dot(seconds=0.5)

        self.assertEqual(len(panel.latched_columns), boot_dot.PANEL_WIDTH)
        self.assertEqual(panel.lit_pixels, {(column, row) for column in (61, 62, 63) for row in (0, 1, 2)})

    def test_lights_only_blue(self):
        panel = run_boot_dot(seconds=0.5)

        self.assertFalse(panel.was_lit_in_another_color)
        for pin in boot_dot.UNLIT_COLOR_PINS:
            self.assertTrue(panel.is_output(pin))
            self.assertFalse(panel.is_high(pin))

    def test_stays_dark_until_the_dot_is_latched(self):
        panel = run_boot_dot(seconds=0.5)

        self.assertFalse(panel.was_lit_before_latch)

    def test_is_on_for_a_second_then_off_for_a_second(self):
        panel = run_boot_dot(seconds=5)

        seconds_lit = {int(lit_at) for lit_at in panel.lit_at}
        self.assertEqual(seconds_lit, {0, 2, 4})

    def test_never_sleeps_with_a_row_lit(self):
        # A row left lit while this sleeps is far brighter than one that is refreshed
        panel = run_boot_dot(seconds=3)

        self.assertFalse(panel.was_lit_during_sleep)
        self.assertFalse(panel.is_lit())

    def test_stops_within_one_refresh_of_the_app_driving_the_panel(self):
        app_starts_at = 0.5
        panel = run_boot_dot(seconds=5, app_starts_at=app_starts_at)

        # The app can start part way through a refresh, which is finished before the next look for the app
        self.assertLess(panel.clock.now, app_starts_at + boot_dot.REFRESH_SECONDS)

    def test_leaves_the_panel_alone_when_the_app_is_already_driving_it(self):
        panel = run_boot_dot(seconds=5, app_starts_at=0)

        self.assertEqual(panel.write_count, 0)

    def test_matches_the_starting_dot_the_app_draws(self):
        status_indicators = STATUS_INDICATORS_SOURCE.read_text()
        (dot_size,) = re.findall(r"^const DOT_SIZE = (\d+);$", status_indicators, re.MULTILINE)
        (blink_ms,) = re.findall(
            r"^  starting: \{ color: 0x0000ff, pattern: blink\((\d+)\) \},$", status_indicators, re.MULTILINE
        )

        self.assertEqual(len(boot_dot.DOT_ROWS), int(dot_size))
        self.assertEqual(len(boot_dot.DOT_COLUMNS), int(dot_size))
        self.assertEqual(boot_dot.DOT_COLUMNS[-1], boot_dot.PANEL_WIDTH - 1)
        self.assertEqual(boot_dot.DOT_ROWS[0], 0)
        self.assertEqual(boot_dot.BLINK_SECONDS * 1000, int(blink_ms))


if __name__ == "__main__":
    unittest.main()
