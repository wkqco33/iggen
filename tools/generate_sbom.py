#!/usr/bin/env python3
"""릴리스 산출물용 SPDX SBOM 생성기.

go.sum에 기록된 Go 모듈 의존성에서 정확한 모듈 버전을 읽어 SPDX 2.3 JSON을 만든다.
바이너리만 스캔하면 의존성이 드러나지 않아 SBOM이 사실상 빈 문서가 되므로,
go.sum을 단일 소스로 사용한다.

사용:
    generate_sbom.py --asset iggen_linux_amd64.tar.gz \
                     --gosum go.sum \
                     --out iggen_linux_amd64.tar.gz.spdx.json
    generate_sbom.py --selftest
"""

from __future__ import annotations

import argparse
import hashlib
import json
import re
import sys
import tempfile
from datetime import datetime, timezone
from pathlib import Path

SCHEMA_VERSION = "SPDX-2.3"
DATA_LICENSE = "CC0-1.0"
SBOM_TOOL_NAME = "iggen-generate_sbom.py"

# SPDX ID에 쓸 수 없는 문자를 '-'로 바꾼다 (SPDXID는 [A-Za-z0-9.-]+ 만 허용).
_INVALID_ID_CHARS = re.compile(r"[^A-Za-z0-9.-]")


def sanitize_id(value: str) -> str:
    cleaned = _INVALID_ID_CHARS.sub("-", value.strip())
    return cleaned or "unknown"


def read_text(path: str) -> str | None:
    """파일을 읽는다. 실패하면 원인을 출력하고 None을 돌려준다."""
    try:
        return Path(path).read_text(encoding="utf-8", errors="replace")
    except OSError as error:
        print(f"error: cannot read {path}: {error}", file=sys.stderr)
        return None


def write_text(path: str, text: str) -> bool:
    try:
        Path(path).write_text(text, encoding="utf-8")
        return True
    except OSError as error:
        print(f"error: cannot write {path}: {error}", file=sys.stderr)
        return False


def write_bytes(path: str, data: bytes) -> bool:
    try:
        Path(path).write_bytes(data)
        return True
    except OSError as error:
        print(f"error: cannot write {path}: {error}", file=sys.stderr)
        return False


def sha256_of(path: str) -> str | None:
    digest = hashlib.sha256()
    try:
        with open(path, "rb") as handle:
            for chunk in iter(lambda: handle.read(1024 * 1024), b""):
                digest.update(chunk)
    except OSError as error:
        print(f"error: cannot hash {path}: {error}", file=sys.stderr)
        return None
    return digest.hexdigest()


def parse_json(text: str) -> dict | None:
    """JSON을 파싱한다. 실패하면 원인을 출력하고 None을 돌려준다."""
    try:
        return json.loads(text)
    except json.JSONDecodeError as error:
        print(f"error: invalid JSON: {error}", file=sys.stderr)
        return None


def parse_gosum(text: str) -> list[dict[str, str]]:
    """go.sum 텍스트를 모듈 의존성 목록으로 파싱한다.

    각 줄은 '<module> <version> <hash>' 형식이다. 'h1:' 해시를 가진 줄만 실제
    의존성으로 보고, go.mod 해시 줄('/go.mod' 접미사)은 제외한다.
    module@version 기준으로 중복을 제거하고 module, version 순으로 정렬한다.
    """
    entries: dict[tuple[str, str], dict[str, str]] = {}
    for line in text.splitlines():
        parts = line.split()
        if len(parts) < 3:
            continue
        module, version, digest = parts[0], parts[1], parts[2]
        if not digest.startswith("h1:"):
            continue
        if module.endswith("/go.mod") or version.endswith("/go.mod"):
            continue
        entries[(module, version)] = {"module": module, "version": version}
    return [entries[key] for key in sorted(entries)]


def build_document(asset_name: str, asset_sha256: str, modules: list[dict[str, str]]) -> dict:
    created = datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
    namespace = f"https://github.com/wkqco33/iggen/sbom/{sanitize_id(asset_name)}-{asset_sha256}"

    asset_spdx_id = f"SPDXRef-Package-{sanitize_id(asset_name)}"
    spdx_packages: list[dict] = [
        {
            "name": asset_name,
            "SPDXID": asset_spdx_id,
            "versionInfo": "NOASSERTION",
            "downloadLocation": "NOASSERTION",
            "filesAnalyzed": False,
            "licenseConcluded": "MIT",
            "licenseDeclared": "MIT",
            "copyrightText": "NOASSERTION",
            "checksums": [{"algorithm": "SHA256", "checksumValue": asset_sha256}],
        }
    ]

    relationships: list[dict] = [
        {
            "spdxElementId": "SPDXRef-DOCUMENT",
            "relationshipType": "DESCRIBES",
            "relatedSpdxElement": asset_spdx_id,
        }
    ]

    for module in modules:
        coordinate = f"{module['module']}@{module['version']}"
        spdx_id = f"SPDXRef-Package-{sanitize_id(coordinate)}"
        spdx_packages.append(
            {
                "name": module["module"],
                "SPDXID": spdx_id,
                "versionInfo": module["version"],
                "downloadLocation": "NOASSERTION",
                "filesAnalyzed": False,
                "licenseConcluded": "NOASSERTION",
                "licenseDeclared": "NOASSERTION",
                "copyrightText": "NOASSERTION",
                "externalRefs": [
                    {
                        "referenceCategory": "PACKAGE-MANAGER",
                        "referenceType": "purl",
                        "referenceLocator": f"pkg:golang/{module['module']}@{module['version']}",
                    }
                ],
            }
        )
        relationships.append(
            {
                "spdxElementId": asset_spdx_id,
                "relationshipType": "DEPENDS_ON",
                "relatedSpdxElement": spdx_id,
            }
        )

    return {
        "spdxVersion": SCHEMA_VERSION,
        "dataLicense": DATA_LICENSE,
        "SPDXID": "SPDXRef-DOCUMENT",
        "name": f"{asset_name} SBOM",
        "documentNamespace": namespace,
        "creationInfo": {
            "created": created,
            "creators": [f"Tool: {SBOM_TOOL_NAME}"],
        },
        "packages": spdx_packages,
        "relationships": relationships,
    }


def generate(asset: str, gosum_paths: list[str], out_path: str) -> int:
    modules: dict[tuple[str, str], dict[str, str]] = {}
    for gosum_path in gosum_paths:
        text = read_text(gosum_path)
        if text is None:
            return 1
        for module in parse_gosum(text):
            modules[(module["module"], module["version"])] = module
    if not modules:
        print(
            "error: no Go module dependencies found (only go.mod hashes or empty go.sum)",
            file=sys.stderr,
        )
        return 1

    digest = sha256_of(asset)
    if digest is None:
        return 1

    asset_name = Path(asset).name
    ordered = [modules[key] for key in sorted(modules)]
    document = build_document(asset_name, digest, ordered)
    if not write_text(out_path, json.dumps(document, indent=2) + "\n"):
        return 1

    print(f"SBOM written: {out_path} ({len(document['packages'])} packages)")
    return 0


SELFTEST_GOSUM = """github.com/wkqco33/wcli v0.2.3 h1:aaa
github.com/wkqco33/wcli v0.2.3/go.mod h1:bbb
github.com/wkqco33/wcli v0.2.3 h1:aaa
github.com/example/zeta v1.0.0 h1:ddd
github.com/example/alpha v0.1.0/go.mod h1:fff
github.com/example/zeta v1.0.0/go.mod h1:eee
github.com/wkqco33/LLM_client_go v0.2.0 h1:ccc
"""

SELFTEST_GOMOD_ONLY = """github.com/example/alpha v0.1.0/go.mod h1:fff
"""


def require(condition: bool, message: str) -> None:
    if not condition:
        raise SystemExit(f"selftest failed: {message}")


def selftest() -> int:
    modules = parse_gosum(SELFTEST_GOSUM)
    coordinates = [f"{module['module']}@{module['version']}" for module in modules]
    require(
        coordinates
        == [
            "github.com/example/zeta@v1.0.0",
            "github.com/wkqco33/LLM_client_go@v0.2.0",
            "github.com/wkqco33/wcli@v0.2.3",
        ],
        f"go.sum 파싱/필터/중복 제거/정렬이 잘못되었습니다: {coordinates}",
    )

    with tempfile.TemporaryDirectory() as tmp:
        asset = str(Path(tmp) / "iggen_test.tar.gz")
        gosum_path = str(Path(tmp) / "go.sum")
        gomod_only_path = str(Path(tmp) / "go.mod.sum")
        missing_path = str(Path(tmp) / "missing.sum")
        out_path = str(Path(tmp) / "out.spdx.json")

        require(write_bytes(asset, b"payload"), "asset 생성이 실패했습니다")
        require(
            generate(asset, [missing_path], out_path) == 1,
            "go.sum 없이 성공하면 안 됩니다",
        )
        require(write_text(gomod_only_path, SELFTEST_GOMOD_ONLY), "go.mod 해시 파일 생성 실패")
        require(
            generate(asset, [gomod_only_path], out_path) == 1,
            "go.mod 해시만 있는 go.sum으로 성공하면 안 됩니다",
        )
        require(write_text(gosum_path, SELFTEST_GOSUM), "go.sum 생성이 실패했습니다")
        require(generate(asset, [gosum_path], out_path) == 0, "SBOM 생성이 실패했습니다")

        raw = read_text(out_path)
        require(raw is not None, "SBOM을 읽을 수 없습니다")
        parsed = parse_json(raw or "{}")
        if parsed is None:
            raise SystemExit("selftest failed: SBOM JSON을 파싱할 수 없습니다")
        document = parsed

    require(document.get("spdxVersion") == SCHEMA_VERSION, "spdxVersion이 잘못되었습니다")
    require(document.get("dataLicense") == DATA_LICENSE, "dataLicense가 잘못되었습니다")
    require(document.get("SPDXID") == "SPDXRef-DOCUMENT", "SPDXID가 잘못되었습니다")

    ids = {package["SPDXID"] for package in document["packages"]}
    require("SPDXRef-Package-iggen-test.tar.gz" in ids, f"asset 패키지 누락: {ids}")
    require(
        "SPDXRef-Package-github.com-wkqco33-wcli-v0.2.3" in ids,
        f"wcli 패키지 누락: {ids}",
    )
    require(
        "SPDXRef-Package-github.com-example-alpha-v0.1.0" not in ids,
        "go.mod 해시만 있는 모듈이 포함되었습니다",
    )
    require(
        len([p for p in document["packages"] if p["name"] == "github.com/wkqco33/wcli"]) == 1,
        "중복 의존성이 제거되지 않았습니다",
    )

    asset_package = next(p for p in document["packages"] if p["name"] == "iggen_test.tar.gz")
    expected_digest = hashlib.sha256(b"payload").hexdigest()
    require(
        asset_package["checksums"][0]["checksumValue"] == expected_digest,
        "asset 체크섬이 잘못되었습니다",
    )
    require(asset_package["licenseConcluded"] == "MIT", "asset licenseConcluded가 잘못되었습니다")
    require(asset_package["licenseDeclared"] == "MIT", "asset licenseDeclared가 잘못되었습니다")

    wcli = next(p for p in document["packages"] if p["name"] == "github.com/wkqco33/wcli")
    require(wcli["versionInfo"] == "v0.2.3", "wcli 버전이 잘못되었습니다")
    require(wcli["downloadLocation"] == "NOASSERTION", "wcli downloadLocation이 잘못되었습니다")
    require(wcli["filesAnalyzed"] is False, "wcli filesAnalyzed가 잘못되었습니다")
    require(
        wcli["externalRefs"][0]["referenceLocator"]
        == "pkg:golang/github.com/wkqco33/wcli@v0.2.3",
        "purl이 잘못되었습니다",
    )

    relations = {
        (entry["spdxElementId"], entry["relationshipType"], entry["relatedSpdxElement"])
        for entry in document["relationships"]
    }
    asset_id = "SPDXRef-Package-iggen-test.tar.gz"
    require(
        ("SPDXRef-DOCUMENT", "DESCRIBES", asset_id) in relations,
        "DESCRIBES 관계가 없습니다",
    )
    for module in modules:
        dependency_id = "SPDXRef-Package-" + sanitize_id(
            f"{module['module']}@{module['version']}"
        )
        require(
            (asset_id, "DEPENDS_ON", dependency_id) in relations,
            f"asset -> {module['module']} DEPENDS_ON 관계가 없습니다",
        )

    print("selftest OK")
    return 0


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description="Generate an SPDX SBOM for a release asset")
    parser.add_argument("--asset", help="release artifact file")
    parser.add_argument(
        "--gosum",
        action="append",
        default=None,
        help="go.sum file (repeatable, defaults to go.sum)",
    )
    parser.add_argument("--out", help="output SPDX JSON path")
    parser.add_argument("--selftest", action="store_true", help="run the built-in self test")
    args = parser.parse_args(argv)

    if args.selftest:
        return selftest()
    if not args.asset or not args.out:
        parser.error("--asset and --out are required")
    gosum_paths = args.gosum if args.gosum else ["go.sum"]
    return generate(args.asset, gosum_paths, args.out)


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
