import json
import threading
import unittest
from http.server import BaseHTTPRequestHandler, HTTPServer

from pinto import MiniAppRegistration, PintoAuth, PintoError

APP = {
    "app_id": "pinto-app_x",
    "name": "Demo",
    "endpoint_url": "https://demo.example",
    "bot_id": None,
    "scopes": ["openid", "profile"],
    "allowed_domains": ["demo.example"],
    "is_active": True,
}


class Handler(BaseHTTPRequestHandler):
    def do_POST(self):
        self.do_GET()

    def do_GET(self):
        self.server.user_agents.append(self.headers["User-Agent"])
        app_id = self.path.rsplit("/", 1)[-1]
        status, body = {
            "pinto-app_x": (200, {"ok": True, "data": APP}),
            "a%2Fb": (200, {"ok": True, "data": {**APP, "app_id": "a/b"}}),
            "rejected": (200, {"ok": False, "error": "app disabled"}),
        }.get(app_id, (404, {"ok": False}))
        self.send_response(status)
        self.end_headers()
        self.wfile.write(json.dumps(body).encode())

    def log_message(self, *args):
        pass


def make_auth(**kwargs):
    return PintoAuth(client_id="pinto-app_x", redirect_uri="http://localhost/cb", **kwargs)


class TestEnvironment(unittest.TestCase):
    def test_defaults_to_production(self):
        auth = make_auth()
        self.assertEqual(auth.sso_base_url, "https://api.pinto-app.com")
        self.assertEqual(auth.api_base_url, "https://developers.pinto-app.com")

    def test_development_hosts(self):
        auth = make_auth(environment="development")
        self.assertEqual(auth.sso_base_url, "https://api-dev.pinto-app.com")
        self.assertEqual(
            auth.api_base_url, "https://developers-pinto-backend.pinto-thai.workers.dev"
        )

    def test_explicit_host_overrides_only_that_host(self):
        auth = make_auth(environment="development", sso_base_url="http://localhost:9/")
        self.assertEqual(auth.sso_base_url, "http://localhost:9")
        self.assertIn("workers.dev", auth.api_base_url)

    def test_unknown_environment_is_rejected(self):
        with self.assertRaises(PintoError):
            make_auth(environment="staging")


class TestGetMiniApp(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.server = HTTPServer(("127.0.0.1", 0), Handler)
        cls.server.user_agents = []
        threading.Thread(target=cls.server.serve_forever, daemon=True).start()
        base = f"http://127.0.0.1:{cls.server.server_port}"
        cls.auth = make_auth(api_base_url=base, sso_base_url=base)

    @classmethod
    def tearDownClass(cls):
        cls.server.shutdown()
        cls.server.server_close()

    def test_defaults_to_client_id(self):
        app = self.auth.get_mini_app()
        self.assertIsInstance(app, MiniAppRegistration)
        self.assertEqual(app.name, "Demo")
        self.assertEqual(app.scopes, ["openid", "profile"])
        self.assertTrue(app.is_active)

    def test_escapes_app_id(self):
        self.assertEqual(self.auth.get_mini_app("a/b").app_id, "a/b")

    def test_not_found(self):
        with self.assertRaisesRegex(PintoError, "404"):
            self.auth.get_mini_app("missing")

    def test_error_envelope(self):
        with self.assertRaisesRegex(PintoError, "app disabled"):
            self.auth.get_mini_app("rejected")

    def test_every_request_sends_sdk_user_agent(self):
        # Cloudflare answers urllib's default User-Agent with 403 (error 1010).
        self.server.user_agents.clear()
        for call in (
            self.auth.get_mini_app,
            lambda: self.auth.exchange_code("code", "verifier"),
            lambda: self.auth.refresh_token("refresh"),
            lambda: self.auth.get_user_profile("token"),
        ):
            try:
                call()
            except PintoError:
                pass
        self.assertEqual(self.server.user_agents, ["pinto-sdk-python"] * 4)


if __name__ == "__main__":
    unittest.main()
