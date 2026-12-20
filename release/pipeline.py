import json
import os
import sys
from pathlib import Path

from changes import changelog_commit
from github import check_remote, guard
from history import candidate, git
from preview import prepare
from publish import publish
from verify import require

PREVIEW = Path("dist/preview")
FINAL = Path("dist/final")


def output(name, value):
    with open(os.environ["GITHUB_OUTPUT"], "a") as out:
        print(f"{name}={value}", file=out)


def decision():
    scheduled = os.environ["GITHUB_EVENT_NAME"] == "schedule"
    if scheduled and os.environ.get("SCHEDULE_ENABLED") != "true":
        return
    plan = candidate(scheduled=scheduled)
    if not plan:
        print("No eligible release")
        return
    require(plan["source"] == os.environ["GITHUB_SHA"], "unexpected checkout")
    check_remote(plan)
    publish_requested = scheduled or os.environ.get("MODE") == "publish"
    if publish_requested:
        guard(plan, scheduled, os.environ.get("EXPECTED_SHA"), os.environ.get("EXPECTED_TAG"))
    output("mode", "publish" if publish_requested else "preview")
    output("tag", plan["tag"])


def load(dest):
    return json.loads((dest / "candidate.json").read_text())


def main(step):
    require(os.environ["GITHUB_REF"] == "refs/heads/master", "run only on master")
    if step == "decision":
        decision()
    elif step == "preview":
        plan = candidate()
        prepare(plan, PREVIEW)
        with open(os.environ["GITHUB_STEP_SUMMARY"], "a") as summary:
            print("Source", plan["source"], "Previous", plan["previous"], file=summary)
            print((PREVIEW / "notes.md").read_text(), file=summary)
            print("```\n" + (PREVIEW / "SHA256SUMS").read_text() + "```", file=summary)
    elif step == "merge":
        plan = load(PREVIEW)
        guard(plan, os.environ["GITHUB_EVENT_NAME"] == "schedule",
              os.environ.get("EXPECTED_SHA"), os.environ.get("EXPECTED_TAG"))
        output("commit", changelog_commit(plan, PREVIEW / "CHANGELOG.md"))
    elif step == "final":
        plan = candidate()
        require(plan["source"] == os.environ["MERGED_SHA"], "unexpected release checkout")
        require(git("diff", "--name-only", load(PREVIEW)["source"], "HEAD")
                in ("", "CHANGELOG.md"), "unexpected changes")
        require(plan["tag"] == load(PREVIEW)["tag"], "version changed")
        prepare(plan, FINAL)
        for file in ("notes.md", "CHANGELOG.md"):
            require((FINAL / file).read_bytes() == (PREVIEW / file).read_bytes(),
                    "reviewed notes changed")
        require(Path("CHANGELOG.md").read_bytes() == (FINAL / "CHANGELOG.md").read_bytes(),
                "incorrect changelog")
    elif step == "publish":
        publish(load(FINAL), FINAL)
    else:
        raise ValueError("unexpected step")


if __name__ == "__main__":
    main(sys.argv[1])
