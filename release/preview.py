import difflib
import json
import os
import shutil
import subprocess
import tempfile
from pathlib import Path

from history import ROOT, candidate, changelog, git
from verify import TARGETS, paths, require, verify

TOOLS = ROOT / ".tools/release"


def run(*cmd, **kw):
    subprocess.run(cmd, check=True, **kw)


def scan():
    for system, arch in TARGETS:
        print("Scanning", system, arch, flush=True)
        run(TOOLS / "govulncheck", "./...",
            env=dict(os.environ, GOOS=system, GOARCH=arch, CGO_ENABLED="0"))


def package(plan, dest):
    version = plan["tag"][1:]
    with tempfile.TemporaryDirectory() as tmp:
        clone = Path(tmp) / "candidate"
        git("clone", "--no-local", "--quiet", str(ROOT), str(clone))
        git("checkout", "--detach", "--quiet", plan["source"], cwd=clone)
        git("-c", "tag.gpgSign=false", "tag", plan["tag"], cwd=clone)
        git("remote", "set-url", "origin", "https://github.com/ppicom/dietopro-mcp.git", cwd=clone)
        env = {k: v for k, v in os.environ.items()
               if k in {"HOME", "PATH", "TMPDIR", "GOPATH", "GOCACHE", "GOMODCACHE"}}
        env.update(GOPROXY="off", GOTOOLCHAIN="local")
        run(TOOLS / "goreleaser", "release", "--skip=publish,announce", cwd=clone, env=env)
        verify(clone / "dist", version)
        dest.mkdir(parents=True, exist_ok=True)
        for name in paths(version) + ["SHA256SUMS"]:
            shutil.copyfile(clone / "dist" / name, dest / name)


def prepare(plan, dest):
    require(git("rev-parse", "HEAD") == plan["source"], "candidate changed")
    require(not git("status", "--porcelain"), "start with a clean checkout")
    run("make", "check", "MISE=")
    run(TOOLS / "actionlint", *sorted(ROOT.glob(".github/workflows/*.yml")))
    run(TOOLS / "goreleaser", "check")
    scan()
    package(plan, dest)
    old = Path("CHANGELOG.md").read_text() if Path("CHANGELOG.md").exists() else ""
    section, new = changelog(plan, old)
    patch = difflib.unified_diff(old.splitlines(True), new.splitlines(True),
                                 "a/CHANGELOG.md", "b/CHANGELOG.md")
    (dest / "changelog.diff").write_text("".join(patch))
    (dest / "CHANGELOG.md").write_text(new)
    (dest / "notes.md").write_text(section + "\n")
    (dest / "candidate.json").write_text(json.dumps(plan, indent=2) + "\n")
    print(f"Verified {plan['tag']} at {plan['source']} in {dest}")


if __name__ == "__main__":
    plan = candidate()
    if plan:
        prepare(plan, ROOT / "dist" / plan["source"])
    else:
        print("No releasable commits")
