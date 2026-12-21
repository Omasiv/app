#!/usr/bin/env python3
"""Writes the third-party notices shown in About > Acknowledgements (ADR 0158).

It lists the Go modules built into the app (with the release tags), the Go runtime and gomobile's bridge, and the C
libraries compiled into the image modules. build-core-xcframework.sh runs it with --core on the copy of core/ that it
binds, where gomobile can raise versions, so the notices match what ships. --check fails when the file is stale.
"""
import json
import os
import subprocess
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
CORE = os.path.join(ROOT, "core")
if "--core" in sys.argv:
    CORE = os.path.abspath(sys.argv[sys.argv.index("--core") + 1])
OUT = os.path.join(ROOT, "apple/Packages/OmasivUI/Sources/OmasivUI/Resources/Acknowledgements.json")
PREFIXES = ("licen", "copying")


def go(*args):
    return subprocess.run(["go", *args], cwd=CORE, check=True, capture_output=True, text=True).stdout


def read(path):
    with open(path, encoding="utf-8") as f:
        return f.read().strip()


def licence_in(directory):
    names = sorted(n for n in os.listdir(directory)
                   if n.lower().startswith(PREFIXES) and os.path.isfile(os.path.join(directory, n)))
    if names:
        return "\n\n".join(read(os.path.join(directory, n)) for n in names)
    raise SystemExit(f"gen-acknowledgements: no licence file in {directory}")


def entries():
    lines = go("list", "-mod=readonly", "-tags", "nodynamic,wasm2go", "-deps",
               "-f", "{{with .Module}}{{if not .Main}}{{.Path}}\t{{.Version}}\t{{.Dir}}{{end}}{{end}}", "./...")
    modules = sorted({tuple(line.split("\t")) for line in lines.splitlines() if line}, key=lambda m: m[0].lower())
    found = []
    for path, version, directory in modules:
        found.append({"name": path, "version": version, "text": licence_in(directory)})
        lib = os.path.join(directory, "lib")
        for name in sorted(os.listdir(lib)) if os.path.isdir(lib) else []:
            if name.startswith("LICENSE."):
                found.append({"name": f"{name.split('.', 1)[1]} (in {path})", "version": "", "text": read(os.path.join(lib, name))})
    # Homebrew's Go leaves its LICENSE out; Go and golang.org/x share the same text, kept in scripts/licences/go.txt.
    go_licence = read(os.path.join(ROOT, "scripts/licences/go.txt"))
    found.append({"name": "Go runtime and standard library", "version": go("env", "GOVERSION").strip(),
                  "text": go_licence})
    mobile = subprocess.run(["go", "list", "-m", "-f", "{{.Version}}", "golang.org/x/mobile"], cwd=CORE,
                            capture_output=True, text=True).stdout.strip()
    found.append({"name": "golang.org/x/mobile (gomobile bridge)", "version": mobile, "text": go_licence})
    found.append({"name": "dav1d (in github.com/gen2brain/avif)", "version": "",
                  "text": read(os.path.join(ROOT, "scripts/licences/dav1d.txt"))})
    return found


def main():
    text = json.dumps(entries(), indent=1, ensure_ascii=False) + "\n"
    if "--check" in sys.argv:
        current = open(OUT, encoding="utf-8").read() if os.path.exists(OUT) else ""
        if current != text:
            raise SystemExit("gen-acknowledgements: Acknowledgements.json is stale; run scripts/gen-acknowledgements.py")
        return
    os.makedirs(os.path.dirname(OUT), exist_ok=True)
    with open(OUT, "w", encoding="utf-8") as f:
        f.write(text)
    print(f"gen-acknowledgements: {OUT}")


if __name__ == "__main__":
    main()
