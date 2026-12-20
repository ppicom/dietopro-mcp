import unittest
from unittest.mock import patch

from dependencies import eligible, safe_files


def change(name, diff):
    return {"filename": name, "status": "modified", "changes": len(diff.splitlines()), "patch": diff}


class DependencyTests(unittest.TestCase):
    def test_group(self):
        minor = change("go.mod", "- a v1.2.3\n+ a v1.3.0")
        patch_update = change("go.mod", "- b v0.2.1\n+ b v0.2.2")
        self.assertTrue(safe_files([minor, patch_update]))
        for diff in ["-go 1.27\n+go 1.28", "- a v1.2.3\n+ a v2.0.0",
                     "- a v0.1.0\n+ a v0.2.0", "+replace a => b", "- a v1.2.3\n+ a v1.3.0-rc"]:
            self.assertFalse(safe_files([minor, change("go.mod", diff)]))
        self.assertFalse(safe_files([minor, change("mise.toml", "+go = '1.28'")]))

    @patch("dependencies.versions")
    def test_action(self, tags):
        old, new = "a" * 40, "b" * 40
        tags.return_value = {old: "v4.2.0", new: "v4.3.0"}
        path = ".github/workflows/check.yml"
        diff = f"-- uses: actions/cache@{old}\n+- uses: actions/cache@{new}"
        self.assertTrue(safe_files([change(path, diff)]))
        self.assertFalse(safe_files([change(path, diff + "\n+run: echo changed")]))

    def test_spoofed_author(self):
        self.assertFalse(eligible({"user": {"login": "not-dependabot"}}, "owner/repo", "sha"))
