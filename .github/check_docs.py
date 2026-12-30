"""Check documentation paths and runnable examples without network access."""
import json
import re
from pathlib import Path
from urllib.parse import unquote, urlsplit

root = Path.cwd()
errors = []
for page in root.rglob("*.md"):
    if set(page.parts) & {".git", "node_modules", "vendor"}:
        continue
    text = page.read_text(encoding="utf-8")
    for href in re.findall(r'(?:\]\(|<img\s+[^>]*?src=")([^\s")]+)', text):
        url = urlsplit(href)
        if url.scheme or url.netloc or not url.path:
            continue
        target = (page.parent / unquote(url.path)).resolve()
        if not target.is_relative_to(root) or not target.exists():
            errors.append(f"{page}: missing {href}")
    if page.parent == root and page.name.startswith("README"):
        minimum = re.search(r"^go (\S+)", Path("go.mod").read_text(), re.M)[1]
        versions = re.findall(r"\bGo\s+([0-9]+\.[0-9]+(?:\.[0-9]+)?)", text)
        if not versions or any(v != minimum and v + ".0" != minimum for v in versions):
            errors.append(f"{page}: document Go {minimum} from go.mod, found {versions}")
    if page.name.startswith("README"):
        for snippet in re.findall(r"^```json\s*\n(.*?)^```", text, re.M | re.S):
            try:
                json.loads(snippet)
            except ValueError as exc:
                errors.append(f"{page}: {exc}")

json.loads(Path("config.json").read_text())

if errors:
    raise SystemExit("\n".join(errors))
