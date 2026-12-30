"""Offline Windows artifact checks. Run with Python 3.10+ and 7-Zip."""
import argparse
import hashlib
import json
import shutil
import subprocess
import tarfile
import tempfile
import zipfile
from pathlib import Path

DESKTOP = {"GoNotes.exe", "LICENSE", "NOTICE.md", "THIRD_PARTY_NOTICES.md", "DEPENDENCY_LICENSES.txt"}
EXTENSION = {"manifest.json", "popup.html", "popup.css", "popup.js", "background.js",
             "content.js", "offscreen.html", "offscreen.js", "THIRD_PARTY_NOTICES.txt",
             *(f"icons/icon{n}.png" for n in (16, 32, 48, 128))}


def check(condition, message):
    if not condition:
        raise SystemExit(message)


def digest(data):
    return hashlib.sha256(data).hexdigest()


def verify(folder, version, signed, stable_names=False):
    portable = f"GoNotes-{version}-windows-amd64-portable.zip"
    installer = f"go-notes-app-setup-{version}-amd64.exe"
    if stable_names:
        installer, portable = "GoNotes-Setup-x64.exe", "GoNotes-Portable-x64.zip"
    archive = f"go-notes-app-{version}-windows-amd64.tar.gz"
    manifest = "update-windows-amd64.json"
    extensions = list(folder.glob("go-notes-web-clipper-*.zip"))
    check(len(extensions) == 1, "Expected exactly one extension")
    files = {portable, installer, extensions[0].name}
    if signed:
        files.update((archive, manifest))
    check({p.name for p in folder.iterdir()} == files | {"SHA256SUMS.txt"}, "Unexpected release files")
    sums = (folder / "SHA256SUMS.txt").read_text("ascii").splitlines()
    check(sorted(sums) == sorted(f"{digest((folder / name).read_bytes())}  {name}" for name in files),
          "Checksum list or file mismatch")
    with zipfile.ZipFile(extensions[0]) as z:
        check(sorted(z.namelist()) == sorted(EXTENSION) and not z.testzip(), "Unexpected extension contents")
        cv = json.loads(z.read("manifest.json"))["version"]
        check(extensions[0].name == f"go-notes-web-clipper-{cv}.zip", "Wrong extension version")
        check(b"MIT License" in z.read("THIRD_PARTY_NOTICES.txt"), "Missing extension license")
    with zipfile.ZipFile(folder / portable) as z:
        check(sorted(z.namelist()) == sorted(DESKTOP), "Unexpected portable contents")
        payload = {name: digest(z.read(name)) for name in DESKTOP}
        licenses = z.read("DEPENDENCY_LICENSES.txt")
        for item in (b"Go runtime", b"Shantell Sans", b"Lucide", b"github.com/egoist/mygo@"):
            check(item in licenses, f"Missing license section {item!r}")
    seven = shutil.which("7z") or r"C:\Program Files\7-Zip\7z.exe"
    with tempfile.TemporaryDirectory() as work:
        subprocess.run([seven, "x", str(folder / installer), f"-o{work}", "-y"],
                       check=True, stdout=subprocess.DEVNULL)
        check(set((Path(work) / ".mygo-files").read_text("utf-8").splitlines()) == DESKTOP,
              "Unexpected MyGo file list")
        for name, checksum in payload.items():
            check(digest((Path(work) / name).read_bytes()) == checksum, f"Installer mismatch: {name}")
    if signed:
        meta = json.loads((folder / manifest).read_bytes())
        check(meta["version"] == version and meta["size"] == (folder / archive).stat().st_size
              and meta["url"].endswith(f"/v{version}/{archive}"), "Wrong update metadata")
        # package.ps1 verifies the Ed25519 signature separately against the configured public key.
        with tarfile.open(folder / archive) as tf:
            check(sorted(tf.getnames()) == sorted(DESKTOP | {".mygo-files"}), "Unexpected update files")
            for name, checksum in payload.items():
                check(tf.getmember(name).isfile() and digest(tf.extractfile(name).read()) == checksum,
                      f"Update payload mismatch: {name}")
    print(f"{version}: package inventory, hashes and desktop payloads match")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("folder", type=Path)
    parser.add_argument("version")
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--stable-names", action="store_true", help="check unsigned GitHub downloads")
    mode.add_argument("--signed", action="store_true", help="expect MyGo update assets")
    args = parser.parse_args()
    verify(args.folder.resolve(), args.version, args.signed, args.stable_names)
