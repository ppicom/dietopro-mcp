import os
import re
import sys
from pathlib import Path

SUBJECT = re.compile(
    r"(?P<type>feat|fix|perf|build|chore|ci|docs|refactor|style|test|revert)"
    r"(?:\((?P<scope>[^()\s]+)\))?(?P<breaking>!)?: \S[^\r\n]*"
)
FOOTER = re.compile(r"^BREAKING[ -]CHANGE: \S", re.MULTILINE)


def classify(message):
    subject = message.split("\n", 1)[0]
    match = SUBJECT.fullmatch(subject)
    if not match:
        raise ValueError("Use a Conventional Commit such as 'fix(plan): count each dish once'")
    if match["breaking"] or FOOTER.search(message):
        return "breaking"
    if match["type"] == "feat":
        return "feature"
    if match["type"] in ("fix", "perf") or subject.startswith("chore(deps): "):
        return "patch"
    return None


def check_title(title, body):
    if "\n" in title or "\r" in title:
        raise ValueError("Use a single-line title")
    if classify(title) != "breaking" and FOOTER.search(body):
        raise ValueError("Mark a breaking PR with ! in the title")


if __name__ == "__main__":
    try:
        if len(sys.argv) == 2:
            classify(Path(sys.argv[1]).read_text())
        else:
            check_title(os.environ["PR_TITLE"], os.environ.get("PR_BODY", ""))
    except ValueError as error:
        sys.exit(str(error))
