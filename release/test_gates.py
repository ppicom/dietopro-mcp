import os
import unittest
from unittest.mock import patch

from changes import matches
from github import check_remote, guard


@patch.dict(os.environ, GITHUB_REF="refs/heads/master", SCHEDULE_ENABLED="true")
class GateTests(unittest.TestCase):
    plan = {"source": "a", "tag": "v0.1.0", "previous": None}

    def test_explicit_approval(self):
        guard(self.plan, False, "a", "v0.1.0")
        for scheduled, sha, tag in [(True, "", ""), (False, "b", "v0.1.0"), (False, "a", "v0.2.0")]:
            with self.assertRaises(ValueError):
                guard(self.plan, scheduled, sha, tag)

    @patch("github.api")
    def test_moved_branch_and_existing_tag(self, api):
        api.return_value = {"object": {"sha": "b"}}
        with self.assertRaisesRegex(ValueError, "master changed"):
            check_remote(self.plan)
        api.side_effect = [{"object": {"sha": "a"}}, [{"ref": "refs/tags/v0.1.0"}]]
        with self.assertRaisesRegex(ValueError, "tag already exists"):
            check_remote(self.plan)

    def test_changelog_only(self):
        commit = {"parents": [{"sha": "a"}], "files": [{"filename": "CHANGELOG.md", "sha": "b"}]}
        self.assertTrue(matches(commit, "b", "a"))
        self.assertFalse(matches(commit, "b", "c"))
        commit["files"].append({"filename": "go.mod"})
        self.assertFalse(matches(commit, "b", "a"))

    @patch("publish.gh")
    @patch("publish.check_remote")
    @patch("publish.verify", side_effect=ValueError("invalid archive"))
    def test_build_failure_blocks_publication(self, verify, remote, gh):
        from pathlib import Path
        from publish import publish
        with patch.dict(os.environ, PUBLISH_APPROVED="true"):
            with self.assertRaisesRegex(ValueError, "invalid archive"):
                publish(self.plan, Path("dist"))
        remote.assert_not_called()
        gh.assert_not_called()
