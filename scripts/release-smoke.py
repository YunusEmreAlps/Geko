"""Check an already installed release locally; does not publish or install anything."""
import argparse
import hashlib
from html.parser import HTMLParser
import json
import os
import platform
from pathlib import Path
import socket
import subprocess
import tempfile
import time
import urllib.request
from urllib.parse import unquote, urlsplit


ASSET_BYTES_LIMIT = 2 << 20
ASSET_TOTAL_LIMIT = 8 << 20
ASSET_COUNT_LIMIT = 32


class AssetReferences(HTMLParser):
    def __init__(self):
        super().__init__()
        self.paths = set()

    def handle_starttag(self, tag, attributes):
        attributes = dict(attributes)
        reference = None
        if tag in ("script", "img"):
            reference = attributes.get("src")
        elif tag == "link" and set(attributes.get("rel", "").lower().split()) & {
            "stylesheet", "icon", "preload", "modulepreload"
        }:
            reference = attributes.get("href")
        if reference is None:
            return
        parsed = urlsplit(reference)
        decoded = unquote(parsed.path)
        if (parsed.scheme or parsed.netloc or parsed.query or parsed.fragment
                or not decoded.startswith("/assets/") or "\\" in decoded
                or any(part in (".", "..", "") for part in decoded.split("/")[2:])):
            raise RuntimeError("dashboard asset must be a local /assets/ path")
        self.paths.add(parsed.path)
        if len(self.paths) > ASSET_COUNT_LIMIT:
            raise RuntimeError("dashboard asset count exceeds limit")


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, request, file, code, message, headers, new_url):
        return None


def read_bounded(response):
    body = response.read(ASSET_BYTES_LIMIT + 1)
    if len(body) > ASSET_BYTES_LIMIT:
        raise RuntimeError("dashboard response size exceeds limit")
    return body


def validate_assets(base, documents):
    """Verify directly referenced packaged assets, without executing JavaScript."""
    parser = AssetReferences()
    for document in documents:
        parser.feed(document)
    parser.close()
    if not parser.paths:
        raise RuntimeError("dashboard references no assets")
    types = {
        ".css": {"text/css"}, ".js": {"text/javascript", "application/javascript"},
        ".mjs": {"text/javascript", "application/javascript"}, ".svg": {"image/svg+xml"},
        ".png": {"image/png"}, ".jpg": {"image/jpeg"}, ".jpeg": {"image/jpeg"},
        ".ico": {"image/x-icon", "image/vnd.microsoft.icon"}, ".woff2": {"font/woff2"},
    }
    opener = urllib.request.build_opener(urllib.request.ProxyHandler({}), NoRedirect())
    assets, total = [], 0
    for path in sorted(parser.paths):
        expected = types.get(Path(unquote(path)).suffix.lower())
        if expected is None:
            raise RuntimeError(f"unsupported dashboard asset: {path}")
        try:
            with opener.open(base + path, timeout=5) as response:
                content_type = response.headers.get_content_type()
                if response.status != 200 or content_type not in expected:
                    raise RuntimeError(f"dashboard asset content type/status invalid: {path}")
                body = read_bounded(response)
        except OSError as error:
            raise RuntimeError(f"dashboard asset unavailable: {path}") from error
        total += len(body)
        if total > ASSET_TOTAL_LIMIT:
            raise RuntimeError("dashboard asset total size exceeds limit")
        assets.append({"path": path, "content_type": content_type,
                       "bytes": len(body), "sha256": hashlib.sha256(body).hexdigest()})
    return assets


def validate_setup(setup, root):
    pinned = setup["mcpServers"]["geko"]["env"]
    if Path(pinned["GEKO_DB_PATH"]) != root / "data" / "geko.db":
        raise RuntimeError("MCP database path was not pinned")
    if Path(pinned.get("GEKO_CONFIG", "")) != root / "geko.yaml":
        raise RuntimeError("MCP config path was not pinned")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("binary", type=Path)
    parser.add_argument("--version", required=True)
    parser.add_argument("--output", type=Path, help="also save machine-readable evidence")
    args = parser.parse_args()
    binary = str(args.binary.resolve())
    version = subprocess.check_output([binary, "version"], text=True, timeout=10)
    if not version.startswith(f"Geko {args.version} "):
        raise RuntimeError("unexpected release version")
    with tempfile.TemporaryDirectory(prefix="geko-release-smoke-") as directory:
        root = Path(directory)
        (root / "geko.yaml").write_text("db_path: data/geko.db\n", encoding="utf-8")
        env = {key: value for key, value in os.environ.items() if not key.startswith("GEKO_")}
        setup = json.loads(subprocess.check_output(
            [binary, "mcp", "setup", "cursor", "--print"], cwd=root, env=env, text=True, timeout=10))
        validate_setup(setup, root)
        with socket.socket() as listener:
            listener.bind(("127.0.0.1", 0))
            port = listener.getsockname()[1]
        base = f"http://127.0.0.1:{port}"
        with (root / "demo.log").open("w+", encoding="utf-8") as log:
            child = subprocess.Popen([binary, "demo", "--no-open", "--listen", f"127.0.0.1:{port}"],
                cwd=root, env=env, stdout=log, stderr=log,
                creationflags=subprocess.CREATE_NO_WINDOW if os.name == "nt" else 0)
            try:
                deadline = time.monotonic() + 120
                while True:
                    if child.poll() is not None:
                        log.seek(0)
                        raise RuntimeError(f"demo exited: {log.read()}")
                    try:
                        with urllib.request.urlopen(base + "/readyz", timeout=2) as response:
                            if response.status == 204:
                                break
                    except OSError:
                        pass
                    if time.monotonic() >= deadline:
                        raise RuntimeError("demo readiness timed out")
                    time.sleep(0.2)
                with urllib.request.urlopen(base + "/api/v1/failures?limit=1", timeout=5) as response:
                    failures = json.load(response)
                if not failures.get("items"):
                    raise RuntimeError("release demo has no seeded failure evidence")
                documents = []
                for path in ("/", "/traces"):
                    with urllib.request.urlopen(base + path, timeout=5) as response:
                        body = read_bounded(response)
                        if response.status != 200 or b"<html" not in body.lower():
                            raise RuntimeError("release dashboard did not return HTML")
                        documents.append(body.decode("utf-8"))
                assets = validate_assets(base, documents)
                result = {"version": args.version, "version_output": version.strip(),
                    "platform": platform.system(), "machine": platform.machine(),
                    "demo_ready": True, "seeded_failures": True, "mcp_absolute_paths": True,
                    "dashboard": True, "asset_delivery_verified": True, "assets": assets,
                    "browser_execution_verified": False,
                    "mcp_command": setup["mcpServers"]["geko"]["command"],
                    "mcp_protocol_verified": False, "hosted_action_verified": False}
                encoded = json.dumps(result, indent=2) + "\n"
                if args.output:
                    args.output.write_text(encoded, encoding="utf-8")
                print(encoded, end="")
            finally:
                child.terminate()
                child.wait(timeout=15)


if __name__ == "__main__":
    main()
