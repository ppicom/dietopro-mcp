import json
import os
import subprocess

from verify import require


def repository():
    return os.environ["GITHUB_REPOSITORY"]


def gh(*args, **kwargs):
    return subprocess.check_output(["gh", *args], text=True, **kwargs).strip()


def api(path, method="GET", **fields):
    cmd = ["api", f"repos/{repository()}/{path}", "--method", method]
    if fields:
        cmd.extend(["--input", "-"])
    return json.loads(gh(*cmd, input=json.dumps(fields) if fields else None))


def master():
    return api("git/ref/heads/master")["object"]["sha"]


def check_remote(plan):
    require(master() == plan["source"], "master changed. Start another preview")
    tag = plan["tag"]
    refs = api(f"git/matching-refs/tags/{tag}")
    require(not any(r["ref"] == "refs/tags/" + tag for r in refs), "tag already exists")
    releases = gh("api", "--paginate", f"repos/{repository()}/releases",
                  "--jq", ".[].tag_name").splitlines()
    require(tag not in releases, "existing release or draft. Follow the recovery guide")


def guard(plan, scheduled, expected_sha, expected_tag):
    require(os.environ.get("GITHUB_REF") == "refs/heads/master", "master only")
    if scheduled:
        require(os.environ.get("SCHEDULE_ENABLED") == "true" and plan["previous"],
                "automatic publication is disabled")
    else:
        require(expected_sha == plan["source"] and expected_tag == plan["tag"],
                "manual publication requires the exact reviewed SHA and tag")
