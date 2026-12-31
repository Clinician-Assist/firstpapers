"""Local PK1-D02 rehearsal using only disposable files and simulated services."""

import json
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

import publish as p


class Places(p.Live):
    def __init__(self, commit):
        super().__init__(commit, b"", "test notes", "wrangler.cmd")
        self.tag = self.entry = None
        self.gh, self.web = {}, {}
        self.partial = {}
        self.writes = []
        self.stop = None

    def cloud(self, path):
        if path == "subdomain":
            return {"subdomain": "test"}
        return [{"id": "firstpapers"}] if self.web else []

    def deploy(self, web):
        self.writes.append("deploy")
        self.web = web.copy()

    def request(self, url, token=None, data=None, optional=False, method=None):
        if url.startswith(p.API + "/releases/assets/"):
            asset_id = int(url.rsplit("/", 1)[1])
            asset = self.partial[asset_id]
            if method == "DELETE":
                if asset["state"] != "starter":
                    raise AssertionError("Deleted a completed upload")
                self.writes.append(("DELETE", asset_id))
                del self.partial[asset_id]
                return b""
            return json.dumps(asset).encode()
        if data is not None:
            if url == self.stop:
                self.partial[42] = dict(id=42, name=url.split("=")[1], state="starter")
                raise ConnectionError()
            self.writes.append(url)
            if url == p.API + "/git/refs":
                self.tag = {"object": {"type": "commit", "sha": data["sha"]}}
                return b"{}"
            if url == p.API + "/releases":
                self.entry = dict(data, id=1, draft=False, prerelease=False)
                return json.dumps(self.entry).encode()
            if url.startswith(p.UPLOAD):
                name = url.split("=")[1]
                if name in self.gh or any(a["name"] == name for a in self.partial.values()):
                    raise AssertionError("Asset name already taken")
                self.gh[name] = data
                return b"{}"
        if url.startswith(p.GH):
            return self.gh.get(url[len(p.GH):])
        if hasattr(self, "base") and url.startswith(self.base):
            return self.web.get(url[len(self.base):] or p.PAGE)
        if "/git/ref/tags/" in url:
            return json.dumps(self.tag).encode() if self.tag else None
        if "/releases/tags/" in url:
            return json.dumps(self.entry).encode() if self.entry else None
        if "/assets?" in url:
            uploaded = [dict(id=i, name=k, state="uploaded") for i, k in enumerate(self.gh, 1)]
            return json.dumps(uploaded + list(self.partial.values())).encode()
        if "/releases?" in url:
            return b"[]"
        raise AssertionError("Unexpected request")


class Rehearsal(unittest.TestCase):
    def setUp(self):
        self.folder = Path(self.enterContext(tempfile.TemporaryDirectory()))
        self.commit = "a" * 40
        self.page = Path("site/index.html").read_bytes()
        self.files = {name: name.encode() for name in p.ZIP}
        self.files[p.LIST] = "".join(f"{p.sha(v)}  {k}\n" for k, v in self.files.items()).encode()
        for name, data in self.files.items():
            (self.folder / name).write_bytes(data)
        self.record = dict(decision="APPROVED", person="Test fixture", role="Approver",
                           qualified=True, time="2026-12-30T12:00:00Z", version=p.VERSION,
                           commit=self.commit, checksums_sha256=p.sha(self.files[p.LIST]))
        self.enterContext(patch.dict(p.os.environ, {
            "GH_TOKEN": "", "CLOUDFLARE_ACCOUNT_ID": "0" * 32,
            "FIRSTPAPERS_URL": "https://firstpapers.test.workers.dev/"}, clear=True))
        self.target = Places(self.commit)
        self.enterContext(patch.object(p, "request", self.target.request))
        self.enterContext(patch.object(p.time, "sleep"))
        self.enterContext(patch("builtins.print"))

    def check(self):
        return p.validate(self.record, self.commit, self.commit, self.folder, self.page, self.page)

    def send(self):
        p.publish(self.target, self.check(), self.page)

    def test_interrupt_resume_and_repeat(self):
        t = self.target
        t.stop = p.UPLOAD + "/releases/1/assets?name=" + p.ZIP[1]
        with self.assertRaises(ConnectionError):
            self.send()
        self.assertEqual(list(t.gh), p.ZIP[:1])
        self.assertEqual(t.partial[42]["state"], "starter")
        t.stop = None
        self.send()
        self.assertFalse(t.partial)
        self.assertEqual(t.writes[3], ("DELETE", 42))
        self.assertEqual(t.gh, self.files)
        self.assertEqual(t.web, {**self.files, p.PAGE: self.page})
        self.assertEqual(len(t.writes), 7)
        self.send()
        self.assertEqual(len(t.writes), 7)

    def test_completed_starter_is_preserved(self):
        t = self.target
        t.stop = p.UPLOAD + "/releases/1/assets?name=" + p.ZIP[1]
        with self.assertRaises(ConnectionError):
            self.send()
        missing = t.github_plan(self.files)
        t.partial[42]["state"] = "uploaded"
        t.writes.clear()
        with self.assertRaisesRegex(ValueError, "Asset changed"):
            t.github_add(missing, self.files)
        self.assertFalse(t.writes)

    def test_unknown_asset_is_preserved(self):
        self.send()
        t = self.target
        t.writes.clear()
        del t.gh[p.ZIP[0]]
        for name, state in (("other.zip", "starter"), (p.ZIP[0], "unknown")):
            t.partial[42] = dict(id=42, name=name, state=state)
            with self.assertRaisesRegex(ValueError, "Unexpected release asset"):
                self.send()
            self.assertFalse(t.writes)

    def test_windows_environment_without_home(self):
        allowed = {key: "fixture" for key in ("PATH", "USERPROFILE", "APPDATA", "LOCALAPPDATA",
                                              "SystemRoot", "CLOUDFLARE_ACCOUNT_ID",
                                              "CLOUDFLARE_API_TOKEN")}
        with patch.dict(p.os.environ, {**allowed, "GH_TOKEN": "excluded"}, clear=True), \
                patch.object(p.subprocess, "run") as run:
            p.Live.deploy(self.target, self.files)
        self.assertEqual(run.call_args.kwargs["env"], {**allowed, "WRANGLER_SEND_METRICS": "false"})

    def test_wrangler_cmd(self):
        exe = str(self.folder / "wrangler.cmd")
        with patch.object(p.shutil, "which", return_value=exe) as which, \
                patch.object(p.subprocess, "check_output", return_value=b"4.177.0") as version, \
                patch.object(p.subprocess, "run") as run:
            self.target.wrangler = p.resolve_wrangler("4.177.0")
            p.Live.deploy(self.target, self.files)
        which.assert_called_once_with("wrangler")
        self.assertEqual(version.call_args.args[0], [exe, "--version"])
        self.assertEqual(run.call_args.args[0], [exe, "deploy", "--config", p.CONFIG])

    def test_missing_wrangler(self):
        with patch.object(p.shutil, "which", return_value=None), \
                self.assertRaisesRegex(ValueError, "Wrangler not found on PATH"):
            p.resolve_wrangler("4.177.0")

    def test_conflicts_before_writes(self):
        t = self.target
        t.web[p.PAGE] = b"withdrawn"
        with self.assertRaises(ValueError):
            self.send()
        self.assertFalse(t.writes)
        t.web.clear()
        self.send()
        t.writes.clear()
        t.web.clear()
        t.gh[p.LIST] = b"changed"
        with self.assertRaises(ValueError):
            self.send()
        self.assertFalse(t.writes)

    def test_approval(self):
        for field, value in dict(decision="NO", qualified=False, version="1", commit="b",
                                 checksums_sha256="b", role="Builder", person="").items():
            with patch.dict(self.record, {field: value}), self.assertRaises(ValueError):
                self.check()
        with self.assertRaises(ValueError):
            p.validate(self.record, self.commit, "bad", self.folder, self.page, self.page)

    def test_inventory_and_page(self):
        self.page = self.page.replace(p.ZIP[0].encode(), b"other.zip")
        with self.assertRaises(ValueError):
            self.check()
        self.page = Path("site/index.html").read_bytes()
        extra = self.folder / "extra.zip"
        extra.touch()
        with self.assertRaises(ValueError):
            self.check()
        extra.unlink()
        archive = self.folder / p.ZIP[0]
        archive.write_bytes(b"changed")
        with self.assertRaises(ValueError):
            self.check()
        archive.unlink()
        with self.assertRaises(ValueError):
            self.check()

    def test_list(self):
        lines = self.files[p.LIST].splitlines(keepends=True)
        for data in (lines[0], lines[0] * 2, b"".join(lines) + lines[0]):
            (self.folder / p.LIST).write_bytes(data)
            self.record["checksums_sha256"] = p.sha(data)
            with self.assertRaises(ValueError):
                self.check()
