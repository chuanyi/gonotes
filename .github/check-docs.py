"""Check local Markdown links in project guides, excluding code samples."""
import re
import sys
from pathlib import Path
from urllib.parse import unquote

root = Path(__file__).resolve().parents[1]
pages = [*root.glob("*.md"), *root.glob("docs/**/*.md"), *root.glob(".github/**/*.md"),
         *root.glob("go-notes-*/README.md"), root / "go-notes-app/CHANGELOG.md",
         root / "go-notes-app/internal/whiteboard/godraw/UPSTREAM.md"]
errors = []
count = 0
for page in pages:
    text = page.read_text(encoding="utf-8")
    text = re.sub(r"^(\x60{3}|~~~).*?^\1[ \t]*$", "", text, flags=re.M | re.S)
    text = re.sub(r"\x60[^\x60\n]+\x60", "", text)
    for link in re.findall(r"\]\(([^()\n]+)\)", text):
        if re.match(r"^(https?://|mailto:)", link):
            continue
        name, _, fragment = unquote(link).partition("#")
        dest = (page.parent / name).resolve() if name else page
        count += 1
        if not dest.is_relative_to(root) or not dest.exists():
            errors.append((page, link))
        elif fragment and dest.suffix == ".md":
            headings = re.findall(r"^#+ (.*)$", dest.read_text(encoding="utf-8"), re.M)
            anchors = {re.sub(r"[^\w -]", "", h.lower()).replace(" ", "-") for h in headings}
            if fragment not in anchors:
                errors.append((page, link))
for page, link in errors:
    print(f"{page.relative_to(root)} -> {link}")
print(f"{len(pages)} pages, {count} local links, {len(errors)} errors")
sys.exit(bool(errors))
