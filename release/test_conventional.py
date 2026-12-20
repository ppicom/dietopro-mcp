import unittest

from conventional import check_title, classify


class CommitTests(unittest.TestCase):
    def test_release_candidates(self):
        for message, kind in [
            ("feat: add meals", "feature"),
            ("chore(deps): upgrade actions", "patch"),
            ("fix!: change format", "breaking"),
            ("docs: guide\n\nBREAKING CHANGE: use new command", "breaking"),
            ("chore(release): v0.2.0", None),
            ("ci: add checks", None),
        ]:
            self.assertEqual(classify(message), kind)

    def test_invalid_titles(self):
        for title in ["", "fix:", "update stuff", "feat: unsafe\nfix: extra", "feat(): add"]:
            with self.assertRaises(ValueError):
                check_title(title, "")
        with self.assertRaises(ValueError):
            check_title("fix: rename field", "BREAKING CHANGE: migrate")
        check_title("fix(api)!: rename field", "BREAKING CHANGE: migrate")
