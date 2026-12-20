import os
import re
import subprocess
from datetime import datetime
from pathlib import Path
from zoneinfo import ZoneInfo

from conventional import classify

ROOT = Path(__file__).resolve().parents[1]
TAG = re.compile(r"v(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)")


def git(*args, cwd="."):
    env = {k: v for k, v in os.environ.items() if not k.startswith("GIT_")}
    return subprocess.check_output(["git", *args], cwd=cwd, text=True, env=env).strip()


def candidate(repo=".", scheduled=False):
    if git("rev-parse", "--is-shallow-repository", cwd=repo) != "false":
        raise ValueError("Fetch full history and tags before releasing")
    tags = git("tag", "--merged", "HEAD", "--sort=-version:refname", cwd=repo)
    previous = next((t for t in tags.splitlines() if TAG.fullmatch(t)), None)
    if not previous and scheduled:
        return None
    span = f"{previous}..HEAD" if previous else "HEAD"
    commits = git("rev-list", "--no-merges", span, cwd=repo).splitlines()
    eligible = []
    for sha in commits:
        message = git("show", "-s", "--format=%B", sha, cwd=repo)
        if classify(message):
            eligible.append(sha)
    if not eligible:
        return None

    cmd = [ROOT / ".tools/release/git-cliff", "--no-exec", "--use-branch-tags",
           "--config", ROOT / "cliff.toml", "--unreleased"]
    for sha in git("rev-list", "--merges", span, cwd=repo).splitlines():
        cmd.extend(["--skip-commit", sha])

    def cliff(*args):
        return subprocess.check_output([*cmd, *args], cwd=repo, text=True).strip()

    version = cliff("--bumped-version")
    if not TAG.fullmatch(version) or git("tag", "--list", version, cwd=repo):
        raise ValueError("Invalid or existing release tag")
    if previous and previous.startswith("v0.") and not version.startswith("v0."):
        raise ValueError("The first stable release needs separate approval")
    notes = cliff("--tag", version)
    if any(sha not in notes for sha in eligible):
        raise ValueError("A releasable commit is missing from the changelog")
    return {"source": git("rev-parse", "HEAD", cwd=repo), "previous": previous,
            "tag": version, "notes": notes}


def changelog(plan, old, date=None):
    date = date or datetime.now(ZoneInfo("Europe/Madrid")).date().isoformat()
    title = "## " + plan["tag"]
    section = plan["notes"].replace(title, f"{title} — {date}", 1).strip()
    body = old.removeprefix("# Changelog\n").lstrip()
    if body.startswith(title + " — "):
        existing = body.split("\n## ", 1)[0].strip()
        if existing.partition("\n")[2] != section.partition("\n")[2]:
            raise ValueError("Existing release entry differs from generated notes")
        return existing, old
    if title + " — " in body:
        raise ValueError("Duplicate changelog entry")
    return section, ("# Changelog\n\n" + section + "\n\n" + body).rstrip() + "\n"
