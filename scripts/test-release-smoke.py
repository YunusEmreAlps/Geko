"""Contract tests for release smoke evidence validation."""
import importlib.util
from contextlib import contextmanager
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
import tempfile
import threading
import unittest

spec = importlib.util.spec_from_file_location("release_smoke", Path(__file__).with_name("release-smoke.py"))
smoke = importlib.util.module_from_spec(spec)
spec.loader.exec_module(smoke)


@contextmanager
def asset_server(routes):
    requests = []

    class Handler(BaseHTTPRequestHandler):
        def do_GET(self):
            requests.append(self.path)
            status, content_type, body = routes.get(self.path, (404, "text/plain", b"missing"))
            self.send_response(status)
            self.send_header("Content-Type", content_type)
            if status == 302:
                self.send_header("Location", body.decode())
            self.end_headers()
            self.wfile.write(body)

        def log_message(self, *_):
            pass

    server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
    thread = threading.Thread(target=server.serve_forever, daemon=True)
    thread.start()
    try:
        yield f"http://127.0.0.1:{server.server_port}", requests
    finally:
        server.shutdown()
        server.server_close()
        thread.join()


class AssetValidationTests(unittest.TestCase):
    document = '<link rel="stylesheet" href="/assets/dashboard.css"><script type="module" src="/assets/workspace.mjs"></script>'

    def test_records_deduplicated_delivery_without_running_scripts(self):
        import hashlib
        routes = {
            "/assets/dashboard.css": (200, "text/css; charset=utf-8", b"body {}"),
            "/assets/workspace.mjs": (200, "text/javascript", b"export const ready = true;"),
        }
        with asset_server(routes) as (base, requests):
            assets = smoke.validate_assets(base, [self.document, self.document])
        self.assertEqual(requests, ["/assets/dashboard.css", "/assets/workspace.mjs"])
        self.assertEqual(len(assets), 2)
        self.assertEqual(assets[1]["sha256"], hashlib.sha256(routes[requests[1]][2]).hexdigest())
        self.assertEqual(assets[1]["bytes"], len(routes[requests[1]][2]))

    def test_missing_module_fails_packaged_binary_check(self):
        with asset_server({"/assets/dashboard.css": (200, "text/css", b"body {}")}) as (base, _):
            with self.assertRaisesRegex(RuntimeError, "workspace.mjs"):
                smoke.validate_assets(base, [self.document])

    def test_html_fallback_is_not_a_working_script(self):
        with asset_server({"/assets/workspace.mjs": (200, "text/html", b"<html>fallback</html>")}) as (base, _):
            with self.assertRaisesRegex(RuntimeError, "content type"):
                smoke.validate_assets(base, ['<script src="/assets/workspace.mjs"></script>'])

    def test_redirect_is_not_followed(self):
        with asset_server({"/assets/workspace.mjs": (302, "text/plain", b"/login")}) as (base, requests):
            with self.assertRaises(RuntimeError):
                smoke.validate_assets(base, ['<script src="/assets/workspace.mjs"></script>'])
            self.assertEqual(requests, ["/assets/workspace.mjs"])

    def test_external_and_traversal_urls_are_rejected_before_fetch(self):
        for path in ["https://example.invalid/script.js", "//example.invalid/script.js", "/assets/../secret.js", "/assets/%2e%2e/secret.js"]:
            with self.subTest(path=path), asset_server({}) as (base, requests):
                with self.assertRaises(RuntimeError):
                    smoke.validate_assets(base, [f'<script src="{path}"></script>'])
                self.assertEqual(requests, [])

    def test_body_size_is_bounded(self):
        with asset_server({"/assets/large.js": (200, "text/javascript", b"x" * ((2 << 20) + 1))}) as (base, _):
            with self.assertRaisesRegex(RuntimeError, "size"):
                smoke.validate_assets(base, ['<script src="/assets/large.js"></script>'])

    def test_total_asset_bytes_are_bounded(self):
        document = "".join(f'<script src="/assets/{i}.js"></script>' for i in range(5))
        routes = {f"/assets/{i}.js": (200, "text/javascript", b"x" * (2 << 20)) for i in range(5)}
        with asset_server(routes) as (base, _):
            with self.assertRaisesRegex(RuntimeError, "total size"):
                smoke.validate_assets(base, [document])

    def test_no_assets_and_excessive_asset_count_are_rejected(self):
        for document in ["<html></html>", "".join(f'<script src="/assets/{i}.js"></script>' for i in range(33))]:
            with asset_server({}) as (base, requests):
                with self.assertRaises(RuntimeError):
                    smoke.validate_assets(base, [document])
                self.assertEqual(requests, [])


class SetupValidationTests(unittest.TestCase):
    def test_rejects_config_that_would_read_another_project(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            setup = {"mcpServers": {"geko": {"command": "geko", "args": ["mcp"], "env": {
                "GEKO_DB_PATH": str(root / "data" / "geko.db"),
                "GEKO_CONFIG": str(root / "elsewhere.yaml"),
            }}}}
            with self.assertRaisesRegex(RuntimeError, "config path"):
                smoke.validate_setup(setup, root)

    def test_accepts_released_command_with_both_project_paths_pinned(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            setup = {"mcpServers": {"geko": {"command": "geko", "args": ["mcp"], "env": {
                "GEKO_DB_PATH": str(root / "data" / "geko.db"),
                "GEKO_CONFIG": str(root / "geko.yaml"),
            }}}}
            smoke.validate_setup(setup, root)

    def test_rejects_relative_database_path(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            setup = {"mcpServers": {"geko": {"env": {
                "GEKO_DB_PATH": "data/geko.db", "GEKO_CONFIG": str(root / "geko.yaml"),
            }}}}
            with self.assertRaisesRegex(RuntimeError, "database path"):
                smoke.validate_setup(setup, root)


if __name__ == "__main__":
    unittest.main()
