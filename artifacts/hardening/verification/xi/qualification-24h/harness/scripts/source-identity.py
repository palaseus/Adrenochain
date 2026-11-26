import pathlib,sys
sys.stdout.write((pathlib.Path(__file__).resolve().parents[1]/"source-fingerprint.json").read_text())
