import functools
import json
import os
import re
import subprocess

BOT = "dependabot[bot]"
MODULE = re.compile(r"(\s*(?:require )?)([\w./-]+) (v[\d.]+)(.*)")
ACTION = re.compile(r"(\s*- uses: )(actions/[\w-]+)@([0-9a-f]{40})(.*)")
VERSION = re.compile(r"v(\d+)\.(\d+)\.(\d+)")


def api(path):
    return json.loads(subprocess.check_output(["gh", "api", "repos/" + path]))


@functools.lru_cache
def versions(action):
    tags = api(action + "/tags?per_page=100")
    return {t["commit"]["sha"]: t["name"] for t in tags if VERSION.fullmatch(t["name"])}


def compatible(old, new):
    if not VERSION.fullmatch(old) or not VERSION.fullmatch(new):
        return False
    a, b = [tuple(map(int, v[1:].split("."))) for v in (old, new)]
    return a[0] == b[0] and a < b and (a[0] > 0 or a[1] == b[1])


def safe_files(files):
    checked = 0
    for f in files:
        name = f["filename"]
        if f["status"] != "modified" or not f.get("patch"):
            return False
        lines = f["patch"].splitlines()
        removed, added = [[line[1:] for line in lines if line.startswith(sign)]
                          for sign in "-+"]
        if len(removed) + len(added) != f["changes"]:
            return False
        if name == "go.sum":
            continue
        if name == "go.mod":
            pattern = MODULE
        elif name.startswith(".github/workflows/"):
            pattern = ACTION
        else:
            return False
        if len(removed) != len(added):
            return False
        for before, after in zip(removed, added):
            a, b = pattern.fullmatch(before), pattern.fullmatch(after)
            if not a or not b or (a[1], a[2], a[4]) != (b[1], b[2], b[4]):
                return False
            old, new = a[3], b[3]
            if pattern is ACTION:
                tags = versions(a[2])
                old, new = tags.get(old, ""), tags.get(new, "")
            if not compatible(old, new):
                return False
            checked += 1
    return checked > 0


def eligible(pr, repo, sha):
    return (pr["user"]["login"] == BOT and pr["state"] == "open" and not pr["draft"]
            and pr["base"]["ref"] == "master" and pr["head"]["repo"]["full_name"] == repo
            and pr["head"]["ref"].startswith("dependabot/") and pr["head"]["sha"] == sha
            and pr["title"].startswith("chore(deps): ") and pr["commits"] == 1
            and not re.search(r"breaking[ -]change|maintainer changes", pr["body"] or "", re.I))


def main():
    repo = os.environ["GITHUB_REPOSITORY"]
    sha = os.environ["CHECKED_SHA"]
    number = int(os.environ["PR_NUMBER"])
    endpoint = f"{repo}/pulls/{number}"
    pr = api(endpoint)
    if not eligible(pr, repo, sha):
        return
    commit = api(f"{repo}/commits/{sha}")
    if not commit["commit"]["verification"]["verified"] or commit["author"]["login"] != BOT:
        return
    files = api(endpoint + "/files?per_page=100")
    if len(files) != pr["changed_files"] or not safe_files(files):
        print("Manual review required")
        return
    if eligible(api(endpoint), repo, sha):
        subprocess.run(["gh", "pr", "merge", str(number), "--repo", repo, "--auto",
                        "--squash", "--match-head-commit", sha], check=True)


if __name__ == "__main__":
    main()
