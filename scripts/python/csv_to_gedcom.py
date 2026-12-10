#!/usr/bin/env python3
"""
Batch-convert CSV -> GED using local gramps CLI.
Tries to detect which CLI flags your gramps accepts (best-effort),
and writes output files with the .ged extension (e.g. foo.csv -> foo.ged).
"""

from pathlib import Path
import datetime
import glob
import json
import os
import shutil
import subprocess
import sys
import argparse
import re

CSV_DIR = Path("csv")

# Fallback importer/exporter ids
FALLBACK_IMPORT = "csv"
FALLBACK_EXPORT = "gedcom"

# Seconds allowed for a single Gramps conversion.
GRAMPS_TIMEOUT = 600

def gramps_environment():
    """Returns the environment used to run Gramps from the command line.

    Gramps may be installed for a Python version other than the one running
    this script (for example, after a system Python upgrade). In that case its
    site-packages directory is added to PYTHONPATH. DISPLAY and
    WAYLAND_DISPLAY are removed so that plugins do not open modal GUI dialogs
    (e.g. "GExiv2 module not loaded"), which would block the conversion.
    """
    env = dict(os.environ)
    env.pop("DISPLAY", None)
    env.pop("WAYLAND_DISPLAY", None)

    probe = subprocess.run([sys.executable, "-c", "import gramps"],
                           capture_output=True, env=env)
    if probe.returncode != 0:
        patterns = [
            "/usr/lib*/python3*/site-packages",
            "/usr/local/lib*/python3*/site-packages",
            "/usr/lib/python3/dist-packages",
        ]
        candidates = []
        for pattern in patterns:
            for path in sorted(glob.glob(pattern), reverse=True):
                if os.path.isfile(os.path.join(path, "gramps", "grampsapp.py")):
                    candidates.append(path)
        if candidates:
            extra = env.get("PYTHONPATH")
            env["PYTHONPATH"] = os.pathsep.join([candidates[0]] + ([extra] if extra else []))
    return env

def gramps_launcher():
    """Returns the path of the Gramps launcher script, or None."""
    return shutil.which("gramps")

def run(cmd, env):
    """Run command without stdin, return (rc, stdout, stderr).

    Errors starting the command are reported as a failed run, so the caller
    restores the previous GEDCOM file and continues with the next one.
    """
    print("RUN:", " ".join(cmd))
    try:
        p = subprocess.run(cmd, capture_output=True, text=True, env=env,
                           stdin=subprocess.DEVNULL, timeout=GRAMPS_TIMEOUT)
    except subprocess.TimeoutExpired:
        return 1, "", f"timeout after {GRAMPS_TIMEOUT} seconds"
    except OSError as e:
        return 1, "", f"cannot run Gramps: {e}"
    return p.returncode, p.stdout, p.stderr

def get_last_update(csv_path):
    """Returns the source JSON last_update timestamp, or None when unknown."""
    stem = csv_path.stem
    if "_" not in stem:
        return None
    uuid, _, lang = stem.rpartition("_")
    json_path = Path("lang") / lang / (uuid + ".json")
    if not json_path.exists():
        return None
    try:
        data = json.loads(json_path.read_text(encoding="utf-8"))
    except (OSError, ValueError):
        return None
    last_update = data.get("last_update")
    if isinstance(last_update, list):
        last_update = last_update[0] if last_update else None
    try:
        timestamp = int(last_update)
    except (TypeError, ValueError):
        return None
    if timestamp <= 0:
        return None
    return datetime.datetime.fromtimestamp(timestamp, tz=datetime.timezone.utc)

def sanitize_chan(ged_file, last_update):
    """Replaces CHAN DATE/TIME with the record's last-update timestamp.

    The timestamp comes from the source JSON, not from the export run. When the
    source has no valid timestamp, the CHAN block is omitted because the actual
    modification time is unknown.
    """
    text = ged_file.read_text(encoding="utf-8", errors="ignore")
    lines = text.splitlines()
    new_lines = []
    changed = False
    i = 0
    while i < len(lines):
        line = lines[i]
        if line.strip() == "1 CHAN":
            changed = True
            i += 1
            while i < len(lines) and lines[i].startswith(("2 DATE", "3 TIME")):
                i += 1
            if last_update is not None:
                date_text = f"{last_update.day} {last_update.strftime('%b').upper()} {last_update.year}"
                new_lines.append("1 CHAN")
                new_lines.append("2 DATE " + date_text)
                new_lines.append("3 TIME " + last_update.strftime("%H:%M:%S"))
            continue
        new_lines.append(line)
        i += 1
    if changed:
        ged_file.write_text("\n".join(new_lines) + "\n", encoding="utf-8")

def convert_file(csv_path, launcher, env):
    """Converts a single CSV file to GEDCOM. Returns True on success.

    The previous GEDCOM file is restored when Gramps fails, so a failed run
    never leaves a stale file that looks regenerated.
    """
    ged_path = "gedcom/" + csv_path.with_suffix(".ged").name
    print("\n=== Processing:", csv_path.name, "=>", ged_path)
    ged_file = Path(ged_path)
    previous = ged_file.read_bytes() if ged_file.exists() else None
    if previous is not None:
        ged_file.unlink()

    cmd = [sys.executable, "-O", launcher, "--yes", "--quiet",
           "--import", str(csv_path), "--format", "csv",
           "--export", ged_path, "--options", "format=gedcom"]
    rc, out, err = run(cmd, env)
    if rc != 0 or not ged_file.exists() or ged_file.stat().st_size == 0:
        print(f"  ERROR: Gramps failed to convert {csv_path} (exit code {rc})", file=sys.stderr)
        for text in (out, err):
            if text.strip():
                print("  " + "\n  ".join(text.strip().splitlines()[-10:]), file=sys.stderr)
        if previous is not None:
            ged_file.write_bytes(previous)
        elif ged_file.exists():
            ged_file.unlink()
        return False

    # Post-process: strip anything before /gedcom/ from FILE lines (e.g. /mnt/.../gedcom/uuid_en-US.ged -> /gedcom/uuid_en-US.ged)
    try:
        if ged_file.exists():
            text = ged_file.read_text(encoding="utf-8", errors="ignore")
            lines = text.splitlines()
            changed = False
            new_lines = []
            for line in lines:
                if "FILE" in line and "/gedcom/" in line:
                    idx = line.find("/gedcom/")
                    m = re.match(r"^(\s*\d+\s+FILE\s+).*", line)
                    if m:
                        new_line = m.group(1) + line[idx:]
                        if new_line != line:
                            changed = True
                            line = new_line
                new_lines.append(line)
            if changed:
                ged_file.write_text("\n".join(new_lines) + "\n", encoding="utf-8")
                print(f"  Sanitized FILE path in {ged_path}")
            sanitize_chan(ged_file, get_last_update(csv_path))
            print(f"  Sanitized CHAN timestamps in {ged_path}")
    except Exception as e:
        print(f"  Warning: failed to sanitize {ged_path}: {e}")
    return True

def main():
    """Converts every CSV file, the requested filename, or the given CSV paths to GEDCOM.

    Exits with status 1 when any conversion fails.
    """
    parser = argparse.ArgumentParser(description="Convert CSV files to GEDCOM.")
    parser.add_argument("--filename", help="A specific filename to convert.")
    parser.add_argument("csv", nargs="*", help="CSV files to convert (e.g. csv/<uuid>_en-US.csv).")
    args = parser.parse_args()

    if not CSV_DIR.exists():
        sys.exit(f" Directory not found: {CSV_DIR.resolve()}")

    csv_files = []
    if args.csv:
        for name in args.csv:
            csv_path = Path(name)
            if not csv_path.exists():
                sys.exit(f"File not found: {csv_path}")
            csv_files.append(csv_path)
    elif args.filename:
        langs = ["en-US", "es-ES", "pt-BR"]
        for lang in langs:
            csv_filename = f"{args.filename}_{lang}.csv"
            csv_path = CSV_DIR / csv_filename
            if csv_path.exists():
                csv_files.append(csv_path)
            else:
                print(f"File not found: {csv_path}")
    else:
        csv_files = sorted(CSV_DIR.glob("*.csv"))
        if not csv_files:
            print("No CSV files found in", CSV_DIR.resolve())
            return
        print(f"Found {len(csv_files)} CSV files. Beginning conversion attempts...")

    if not csv_files:
        return

    launcher = gramps_launcher()
    if launcher is None:
        sys.exit("ERROR: Gramps was not found in PATH. Install Gramps to generate GEDCOM files.")
    env = gramps_environment()

    failed = [str(p) for p in csv_files if not convert_file(p, launcher, env)]
    if failed:
        print(f"\nERROR: {len(failed)} file(s) were not converted: {', '.join(failed)}", file=sys.stderr)
        sys.exit(1)

if __name__ == "__main__":
    main()
