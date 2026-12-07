#!/usr/bin/env python3
"""Push the School-Everything working tree to GeltraxGT/School-Everything
via the GitHub API.

Why not plain `git push`: the GeltraxGT token is a surrogate that the
egress layer only swaps for api.github.com, not github.com, so git-over-
HTTPS auth fails with "invalid credentials" and the SSH key belongs to
Geltrax69, which has no access to this GT repo. The REST API
(api.github.com) works fine with the same token.

What it does: builds the current working-tree state as blobs + tree +
commit on top of the remote main HEAD (read via the API), then moves
main to it. Local git SHAs will differ from remote SHAs (GitHub
normalises commit dates to UTC), but trees/content are identical.

Standing rule: `all old-repos/` is NEVER pushed. It is excluded by
.gitignore, so `git ls-files` never lists it, and this script refuses
to run if it ever appears in the tracked list.

Run from anywhere: python3 scripts/push-to-github.py "commit message"
"""
import base64
import subprocess
import sys

sys.path.insert(0, "/home/hatch/workspace/custom-connectors/custom.github-geltraxgt/bin")
from backfill import api

OWNER = "GeltraxGT"
REPO = "School-Everything"
SRC = "/home/hatch/workspace/School-Everything"
AUTHOR = {"name": "Geltrax69", "email": "144154602+Geltrax69@users.noreply.github.com"}


def git(*args, text=True):
    return subprocess.check_output(["git", "-C", SRC, *args], text=text)


def main():
    if len(sys.argv) < 2:
        print("usage: push-to-github.py \"commit message\"", file=sys.stderr)
        sys.exit(2)
    message = sys.argv[1]
    remote_head = api("GET", f"/repos/{OWNER}/{REPO}/git/ref/heads/main")["object"]["sha"]
    print(f"remote main: {remote_head[:7]}")
    # Incremental push (2026-12-07): the full-tree create timed out on
    # GitHub once the repo passed ~800 files (HTTP 422 "input was too
    # large"). So reuse the remote tree as the base and send only what
    # changed: new/changed blobs get uploaded, unchanged paths are left
    # to base_tree, deleted paths are sent with sha null. Blob SHAs are
    # git object ids, so the staged SHA from `git ls-files -s` compares
    # directly against the remote tree's SHAs — no upload needed when
    # they match.
    base_tree = api("GET", f"/repos/{OWNER}/{REPO}/git/commits/{remote_head}")["tree"]["sha"]
    remote_tree = api("GET", f"/repos/{OWNER}/{REPO}/git/trees/{remote_head}?recursive=1")["tree"]
    remote_blobs = {e["path"]: e["sha"] for e in remote_tree if e["type"] == "blob"}
    entries = []
    tracked = {}
    for line in git("ls-files", "-s").strip().splitlines():
        # "<mode> <sha> <stage>\t<path>"
        meta, path = line.split("\t", 1)
        mode, sha, _stage = meta.split()
        tracked[path] = (mode, sha)
        if path == "all old-repos" or path.startswith("all old-repos/"):
            print("REFUSED: all old-repos/ must never be pushed", file=sys.stderr)
            sys.exit(1)
        if remote_blobs.get(path) == sha:
            continue
        content = subprocess.check_output(["git", "-C", SRC, "show", f":{path}"])
        try:
            text = content.decode("utf-8")
            blob = api("POST", f"/repos/{OWNER}/{REPO}/git/blobs",
                       {"content": text, "encoding": "utf-8"})
        except UnicodeDecodeError:
            blob = api("POST", f"/repos/{OWNER}/{REPO}/git/blobs",
                       {"content": base64.b64encode(content).decode(), "encoding": "base64"})
        entries.append({"path": path, "mode": mode, "type": "blob", "sha": blob["sha"]})
    for path in remote_blobs:
        if path not in tracked:
            entries.append({"path": path, "mode": "100644", "type": "blob", "sha": None})
    if not entries:
        print("nothing to push: local tree already matches remote main")
        return
    print(f"changed entries: {len(entries)} (base tree {base_tree[:7]})")
    tree = api("POST", f"/repos/{OWNER}/{REPO}/git/trees",
               {"base_tree": base_tree, "tree": entries})
    commit = api("POST", f"/repos/{OWNER}/{REPO}/git/commits", {
        "message": message, "tree": tree["sha"], "parents": [remote_head],
        "author": AUTHOR, "committer": AUTHOR})
    api("PATCH", f"/repos/{OWNER}/{REPO}/git/refs/heads/main",
        {"sha": commit["sha"], "force": False})
    print(f"pushed: {commit['sha']}")
    print(f"https://github.com/{OWNER}/{REPO}/commit/{commit['sha']}")


if __name__ == "__main__":
    main()
