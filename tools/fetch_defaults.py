#!/usr/bin/env python3
"""gitignore.io에서 iggen 기본 템플릿을 받아 defaults.json을 재생성한다.

detector가 만들 수 있는 모든 언어/도구 템플릿과 기본 OS/에디터 템플릿의
gitignore 내용을 내려받아 internal/templates/defaults.json에 JSON으로 저장한다.
이 파일은 API가 실패해도 iggen이 오프라인으로 동작하게 하는 내장 기본값이다.

사용:
    python3 tools/fetch_defaults.py [--output internal/templates/defaults.json]
"""

import argparse
import datetime
import json
import sys
import time
import urllib.error
import urllib.request
from pathlib import Path

API = "https://www.toptal.com/developers/gitignore/api/"

# Templates reachable via the language detector plus the default OS/editor
# templates added by the CLI. Keep in sync with those sources.
TEMPLATES = [
    "c++", "c", "rust", "go", "java", "kotlin", "scala", "python", "node",
    "react", "vuejs", "csharp", "fsharp", "swift", "ruby", "php", "dart",
    "lua", "r", "julia", "elixir", "erlang", "haskell", "clojure", "cmake",
    "terraform", "linux", "macos", "windows", "visualstudiocode",
]


def fetch(name: str, retries: int = 4) -> str:
    req = urllib.request.Request(API + name, headers={"User-Agent": "iggen"})
    last = None
    for attempt in range(retries):
        try:
            with urllib.request.urlopen(req, timeout=30) as resp:
                if resp.status != 200:
                    raise RuntimeError(f"{name}: HTTP {resp.status}")
                return resp.read().decode("utf-8")
        except (urllib.error.HTTPError, urllib.error.URLError, RuntimeError) as e:
            last = e
            time.sleep(1.0 * (attempt + 1))
    raise RuntimeError(f"{name}: giving up after {retries} attempts: {last}")


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--output", default="internal/templates/defaults.json")
    args = parser.parse_args()

    version = datetime.date.today().isoformat()
    templates: dict[str, str] = {}
    skipped = []
    for name in TEMPLATES:
        try:
            body = fetch(name)
        except RuntimeError as e:
            skipped.append(name)
            print(f"WARN: skipping {name}: {e}", file=sys.stderr)
            continue
        templates[name] = body

    payload = {
        "version": version,
        "templates": {name: templates[name] for name in sorted(templates)},
    }
    output = Path(args.output)
    output.parent.mkdir(parents=True, exist_ok=True)
    with output.open("w", encoding="utf-8") as f:
        json.dump(payload, f, ensure_ascii=False, indent=2)
        f.write("\n")
    print(f"Wrote {args.output} with {len(templates)} templates (version {version})")
    if skipped:
        print(f"Skipped {len(skipped)} templates: {', '.join(skipped)}", file=sys.stderr)
    return 0


if __name__ == "__main__":
    sys.exit(main())
