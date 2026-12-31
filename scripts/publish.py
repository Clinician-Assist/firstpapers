"""PK1-D02. Run from the candidate root. No network in --test mode."""

import argparse
import hashlib
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
import time
import urllib.error
import urllib.request
from datetime import datetime
from html.parser import HTMLParser
from pathlib import Path

VERSION = "0.1.0"
TAG = "v" + VERSION
REPO = "Clinician-Assist/firstpapers"
API = "https://api.github.com/repos/" + REPO
UPLOAD = "https://uploads.github.com/repos/" + REPO
GH = f"https://github.com/{REPO}/releases/download/{TAG}/"
ZIP = [f"firstpapers_{VERSION}_{system}_amd64.zip" for system in ("windows", "linux")]
LIST = "checksums.txt"
PAGE = "index.html"
CONFIG = "wrangler.toml"
NOTES = "docs/RELEASE-NOTES.md"


def require(condition, reason):
    if not condition:
        raise ValueError(reason)


def sha(data):
    return hashlib.sha256(data).hexdigest()


def git(*args):
    return subprocess.check_output(["git", *args], stderr=subprocess.DEVNULL)


class Links(HTMLParser):
    def __init__(self):
        super().__init__()
        self.links = []

    def handle_starttag(self, name, attrs):
        if name == "a" and "download" in dict(attrs):
            self.links.append(dict(attrs).get("href"))


def validate(record, commit, tag, folder, page, reviewed):
    require(record["decision"] == "APPROVED" and record["qualified"] is True
            and record["role"] == "Approver" and record["person"].strip()
            and record["person"].lower() not in ("owner", "pending", "ai")
            and datetime.fromisoformat(record["time"]).utcoffset() is not None,
            "Need a verified, timed human approval")
    require(record["version"] == VERSION and record["commit"] == commit == tag
            and re.fullmatch("[0-9a-f]{40}", commit), "Approval, HEAD or local tag differs")
    require(page == reviewed, "Page differs from reviewed commit")
    links = Links()
    links.feed(page.decode())
    require(sorted(links.links) == sorted(ZIP + [LIST]), "Wrong download links")
    require({p.name for p in folder.iterdir()} == set(ZIP + [LIST]),
            "Stage only two archives and checksums.txt")
    files = {}
    for name in ZIP + [LIST]:
        path = folder / name
        require(path.is_file() and not path.is_symlink(), "Expected regular files")
        files[name] = path.read_bytes()
    require(sha(files[LIST]) == record["checksums_sha256"], "List digest differs")
    remaining = set(ZIP)
    for line in files[LIST].decode("ascii").splitlines():
        match = re.fullmatch(r"([0-9a-f]{64}) [ *](\S+)", line)
        require(match and match[2] in remaining, "Extra, duplicate or invalid checksum")
        remaining.remove(match[2])
        require(sha(files[match[2]]) == match[1], "Archive digest differs")
    require(not remaining, "Missing checksum")
    return files


def compare(actual, wanted, name):
    require(actual is None or actual == wanted, "Conflict at " + name + ". Stop and check Recovery.")
    return actual is None


def publish(target, files, page):
    web = {**files, PAGE: page}
    # Inspect both destinations before the first mutation.
    missing = target.github_plan(files)
    deploy = target.worker_plan(web)
    target.github_add(missing, files)
    target.verify("GitHub", files)
    if deploy:
        target.deploy(web)
    target.verify("Cloudflare", web)


class SafeRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, url):
        require(not req.has_header("Authorization") and url.startswith("https://"),
                "Unexpected authenticated redirect")
        return super().redirect_request(req, fp, code, msg, headers, url)


def request(url, token=None, data=None, optional=False, method=None):
    headers = {"User-Agent": "firstpapers-release"}
    if token:
        headers["Authorization"] = "Bearer " + token
    if isinstance(data, dict):
        headers["Content-Type"] = "application/json"
        data = json.dumps(data).encode()
    elif data is not None:
        headers["Content-Type"] = "application/octet-stream"
    req = urllib.request.Request(url, data=data, headers=headers, method=method)
    try:
        with urllib.request.build_opener(SafeRedirect()).open(req, timeout=60) as response:
            return response.read()
    except urllib.error.HTTPError as exc:
        if optional and exc.code == 404:
            return None
        raise


class Live:
    def __init__(self, commit, config, notes, wrangler):
        self.wrangler = wrangler
        self.commit, self.config, self.notes = commit, config, notes
        self.token = os.environ["GH_TOKEN"]
        account = os.environ["CLOUDFLARE_ACCOUNT_ID"]
        require(re.fullmatch("[0-9a-f]{32}", account), "Invalid account setting")
        self.cf = f"https://api.cloudflare.com/client/v4/accounts/{account}/workers/"

    def github(self, path, data=None, optional=False, method=None):
        raw = request(API + path, self.token, data, optional, method=method)
        return None if not raw else json.loads(raw)

    def github_plan(self, files):
        ref = self.github("/git/ref/tags/" + TAG, optional=True)
        self.tag_missing = ref is None
        if ref:
            obj = ref["object"]
            if obj["type"] == "tag":
                obj = self.github("/git/tags/" + obj["sha"])["object"]
            require(obj["type"] == "commit" and obj["sha"] == self.commit, "Remote tag differs")
        release = self.github("/releases/tags/" + TAG, optional=True)
        if release is None:
            # Draft releases are not reliably visible in the by-tag endpoint.
            existing = self.github("/releases?per_page=100")
            require(len(existing) < 100 and not any(r["tag_name"] == TAG for r in existing),
                    "Inspect existing releases before continuing")
        self.starters = {}
        self.release = release
        if not release:
            return list(files)
        require(ref and release["name"] == TAG and release["body"] == self.notes
                and not release["draft"] and not release["prerelease"], "Release differs or withdrawn")
        assets = self.github(f"/releases/{release['id']}/assets?per_page=100")
        names = set()
        for asset in assets:
            name, state = asset["name"], asset["state"]
            require(name in files and state in ("uploaded", "starter")
                    and name not in names and name not in self.starters,
                    "Unexpected release asset")
            if state == "starter":
                require(type(asset["id"]) is int and asset["id"] > 0, "Invalid starter ID")
                self.starters[name] = asset["id"]
            else:
                names.add(name)
        for name in names:
            compare(request(GH + name), files[name], "GitHub/" + name)
        return [name for name in files if name not in names]

    def github_add(self, missing, files):
        if self.tag_missing:
            self.github("/git/refs", {"ref": "refs/tags/" + TAG, "sha": self.commit})
            print("Added tag", TAG, flush=True)
        if not self.release:
            self.release = self.github("/releases", {"tag_name": TAG, "name": TAG,
                                                     "body": self.notes, "target_commitish": self.commit})
            print("Added release", TAG, flush=True)
        for name, asset_id in self.starters.items():
            path = f"/releases/assets/{asset_id}"
            # The upload may have completed while we inspected the Worker.
            current = self.github(path)
            require(current["id"] == asset_id and current["name"] == name
                    and current["state"] == "starter", "Asset changed. Retry publication.")
            self.github(path, method="DELETE")
            print("Removed interrupted upload", name, flush=True)
        for name in missing:
            request(f"{UPLOAD}/releases/{self.release['id']}/assets?name={name}",
                    self.token, files[name])
            print("Added GitHub", name, flush=True)

    def cloud(self, path):
        result = json.loads(request(self.cf + path, os.environ["CLOUDFLARE_API_TOKEN"]))
        require(result["success"], "Cloudflare inventory failed")
        return result["result"]

    def worker_plan(self, web):
        sub = self.cloud("subdomain")["subdomain"]
        require(re.fullmatch("[a-z0-9-]+", sub), "Invalid Worker subdomain")
        self.base = f"https://firstpapers.{sub}.workers.dev/"
        require(self.base == os.environ["FIRSTPAPERS_URL"], "Wrong Worker destination")
        exists = any(s["id"] == "firstpapers" for s in self.cloud("scripts"))
        if not exists:
            return True
        pending = False
        for name, data in web.items():
            actual = request(self.base + ("" if name == PAGE else name), optional=True)
            pending |= compare(actual, data, "Cloudflare/" + name)
        return pending

    def deploy(self, web):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / CONFIG).write_bytes(self.config)
            assets = root / "public"
            assets.mkdir()
            for name, data in web.items():
                (assets / name).write_bytes(data)
            keys = ("PATH", "HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA", "SystemRoot",
                    "CLOUDFLARE_ACCOUNT_ID", "CLOUDFLARE_API_TOKEN")
            env = {k: os.environ[k] for k in keys if k in os.environ}
            env["WRANGLER_SEND_METRICS"] = "false"
            subprocess.run([self.wrangler, "deploy", "--config", CONFIG], cwd=root, env=env,
                           check=True, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
            print("Deployed reviewed Worker assets", flush=True)

    def verify(self, place, files):
        for name, data in files.items():
            url = (GH if place == "GitHub" else self.base) + ("" if name == PAGE else name)
            for delay in (0, 2, 5, 10):
                time.sleep(delay)
                if not compare(request(url, optional=True), data, place + "/" + name):
                    break
            else:
                raise ValueError("Missing public file at " + place + "/" + name)
            print(url, sha(data), flush=True)


def resolve_wrangler(expected):
    executable = shutil.which("wrangler")
    require(executable, "Wrangler not found on PATH. Install the pinned version.")
    executable = os.path.abspath(executable)
    version = subprocess.check_output([executable, "--version"], stderr=subprocess.DEVNULL)
    require(expected in re.findall(r"\b\d+\.\d+\.\d+\b", version.decode()),
            "Wrangler version differs")
    return executable


def live(args):
    require(args.verified and args.approval and args.files,
            "Verify the restricted sign-off and supply --approval, --files and --verified")
    commit = git("rev-parse", "HEAD").decode().strip()
    tag = git("rev-parse", f"refs/tags/{TAG}^{{commit}}").decode().strip()

    def reviewed(name):
        data = git("show", commit + ":" + name)
        require(Path(name).read_bytes() == data, "Changed release input: " + name)
        return data

    reviewed("scripts/publish.py")
    versions = dict(line.split("=") for line in reviewed("tools.lock").decode().splitlines())
    require(sys.version.split()[0] == versions["python"], "Python version differs")
    require(git("--version").decode().split()[-1] == versions["git"], "Git version differs")
    wrangler = resolve_wrangler(versions["wrangler"])
    page = reviewed("site/" + PAGE)
    files = validate(json.loads(args.approval.read_bytes()), commit, tag, args.files,
                     page, git("show", commit + ":site/" + PAGE))
    target = Live(commit, reviewed(CONFIG), reviewed(NOTES).decode().strip(), wrangler)
    print(TAG, commit, sha(files[LIST]), flush=True)
    publish(target, files, page)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    mode = parser.add_mutually_exclusive_group(required=True)
    mode.add_argument("--test", action="store_true")
    mode.add_argument("--live", action="store_true")
    parser.add_argument("--approval", type=Path)
    parser.add_argument("--files", type=Path)
    parser.add_argument("--verified", action="store_true",
                        help="Operator verified human sign-off and qualification in U R It")
    args = parser.parse_args()
    if args.test:
        import unittest
        import test_publish
        suite = unittest.defaultTestLoader.loadTestsFromModule(test_publish)
        return int(not unittest.TextTestRunner(verbosity=2).run(suite).wasSuccessful())
    try:
        live(args)
    except urllib.error.HTTPError as error:
        print("Stopped. HTTP status", error.code, file=sys.stderr)
        return 1
    except ValueError as error:
        print("Stopped.", error if type(error) is ValueError else "Invalid input", file=sys.stderr)
        return 1
    except Exception as error:
        print("Stopped.", type(error).__name__, file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
