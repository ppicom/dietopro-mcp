import os
import subprocess
import tempfile
from pathlib import Path

from github import api, check_remote, gh, repository
from verify import paths, require, verify


def check_assets(release, files, notes):
    require(release["body"].strip() == notes.strip(), "release notes differ")
    require(sorted(a["name"] for a in release["assets"]) == sorted(files),
            "unexpected release assets")
    with tempfile.TemporaryDirectory() as temp:
        for asset in release["assets"]:
            name = asset["name"]
            path = Path(temp) / name
            with path.open("wb") as out:
                subprocess.run(["gh", "api", "-H", "Accept: application/octet-stream",
                                f"repos/{repository()}/releases/assets/{asset['id']}"],
                               stdout=out, check=True)
            require(path.read_bytes() == files[name].read_bytes(), "asset mismatch")


def publish(plan, dest):
    tag = plan["tag"]
    version = tag[1:]
    notes = dest / "notes.md"
    files = {name: dest / name for name in paths(version) + ["SHA256SUMS"]}
    require(os.environ.get("PUBLISH_APPROVED") == "true", "publication disabled")
    verify(dest, version)
    check_remote(plan)
    gh("release", "create", tag, "--repo", repository(), "--draft",
       "--target", plan["source"], "--title", tag, "--notes-file", notes, *files.values())
    drafts = api("releases?per_page=100")
    draft, = [r for r in drafts if r["tag_name"] == tag and r["draft"]]
    require(draft["target_commitish"] == plan["source"], "incorrect draft target")
    check_assets(draft, files, notes.read_text())
    require(not any(ref["ref"] == "refs/tags/" + tag
                    for ref in api("git/matching-refs/tags/" + tag)), "tag collision")
    api("git/refs", "POST", ref="refs/tags/" + tag, sha=plan["source"])
    require(api("git/ref/tags/" + tag)["object"]["sha"] == plan["source"],
            "tag does not match the final commit")
    release = api(f"releases/{draft['id']}", "PATCH", draft=False, prerelease=False)
    require(not release["draft"] and not release["prerelease"], "expected a public release")
    check_assets(release, files, notes.read_text())
    print(release["html_url"])
