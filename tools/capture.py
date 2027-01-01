"""Compatibility entry point: run the current fixture-backed six-page verification."""
import pathlib
import runpy
runpy.run_path(str(pathlib.Path(__file__).with_name("capture_m3.py")), run_name="__main__")
