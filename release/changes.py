import base64
import time
from pathlib import Path

from github import api, check_remote, master, repository
from verify import require


def matches(commit, expected, parent):
    return (len(commit["parents"]) == 1 and commit["parents"][0]["sha"] == parent
            and [f["filename"] for f in commit["files"]] == ["CHANGELOG.md"]
            and commit["files"][0]["sha"] == expected)


def changelog_commit(plan, file):
    source, tag = plan["source"], plan["tag"]
    check_remote(plan)
    expected = blob_sha(file)
    subject = f"chore(release): {tag}"
    current = api(f"commits/{source}")
    if current["commit"]["message"].splitlines()[0].split(" (#")[0] == subject:
        require(Path("CHANGELOG.md").read_bytes() == file.read_bytes(), "review stale entry")
        require([f["filename"] for f in current["files"]] == ["CHANGELOG.md"],
                "unexpected release changes")
        return source

    branch = f"release/{tag}-{source[:12]}"
    refs = api("git/matching-refs/heads/" + branch)
    tip = next((r["object"]["sha"] for r in refs if r["ref"] == "refs/heads/" + branch), None)
    if not tip:
        api("git/refs", "POST", ref="refs/heads/" + branch, sha=source)
        tip = source
    if tip == source:
        fields = {}
        if Path("CHANGELOG.md").exists():
            fields["sha"] = blob_sha(Path("CHANGELOG.md"))
        response = api("contents/CHANGELOG.md", "PUT", branch=branch, message=subject,
                       content=base64.b64encode(file.read_bytes()).decode(), **fields)
        tip = response["commit"]["sha"]
    require(matches(api("commits/" + tip), expected, source), "unexpected changelog commit")
    owner = repository().split("/")[0]
    prs = api(f"pulls?state=open&base=master&head={owner}:{branch}")
    if not prs:
        prs = [api("pulls", "POST", title=subject, base="master", head=branch,
                   body="Update the generated changelog for the verified release candidate.")]
    number = prs[0]["number"]
    for _ in range(90):
        pr = api(f"pulls/{number}")
        require(pr["head"]["sha"] == tip and pr["base"]["sha"] == source
                and pr["title"] == subject and pr["state"] == "open",
                "changelog PR changed. Review before retrying")
        checks = api(f"commits/{tip}/check-runs?per_page=100")["check_runs"]
        required = {r["name"]: r["conclusion"] for r in checks
                    if r["name"] in ("title", "check") and r["app"]["slug"] == "github-actions"}
        require(all(v in (None, "success") for v in required.values()), "PR checks failed")
        if required == {"title": "success", "check": "success"}:
            break
        time.sleep(10)
    else:
        raise TimeoutError("Check the changelog PR and rerun after checks finish")
    check_remote(plan)
    result = api(f"pulls/{number}/merge", "PUT", sha=tip, merge_method="squash",
                 commit_title=subject, commit_message="")
    require(result["merged"], "changelog PR did not merge")
    sha = result["sha"]
    require(matches(api("commits/" + sha), expected, source) and master() == sha,
            "master changed. Stop before tagging")
    return sha


def blob_sha(file):
    from history import git
    return git("hash-object", file)
