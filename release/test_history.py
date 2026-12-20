import tempfile
import unittest

from history import ROOT, candidate, changelog, git


@unittest.skipUnless((ROOT / ".tools/release/git-cliff").exists(), "run make release-tools")
class HistoryTests(unittest.TestCase):
    def setUp(self):
        repo = tempfile.TemporaryDirectory()
        self.addCleanup(repo.cleanup)
        self.repo = repo.name
        self.git = lambda *args: git(*args, cwd=self.repo)
        self.git("init", "-q", "-b", "master")
        self.git("config", "tag.gpgSign", "false")
        self.git("config", "user.name", "Test")
        self.git("config", "user.email", "test@example.invalid")
        self.git("config", "core.hooksPath", "/dev/null")
        self.commit("feat: first tool")

    def commit(self, msg):
        self.git("commit", "--no-gpg-sign", "-q", "--allow-empty", "-m", msg)

    def test_first_and_repeat(self):
        self.assertIsNone(candidate(self.repo, scheduled=True))
        plan = candidate(self.repo)
        self.assertEqual(plan["tag"], "v0.1.0")
        section, text = changelog(plan, "# Changelog\n\n## Older notes")
        self.assertTrue(text.endswith("Older notes\n"))
        self.assertEqual(changelog(plan, text), (section, text))
        self.git("tag", "v0.1.0")
        self.commit("chore(release): v0.1.0")
        self.commit("docs: add usage")
        self.assertIsNone(candidate(self.repo))
        self.commit("invalid")
        with self.assertRaises(ValueError):
            candidate(self.repo)

    def test_bumps(self):
        self.git("tag", "v0.1.0")
        for msg, version, heading in [
            ("chore(deps): update sdk", "v0.1.1", "Dependencies"),
            ("fix(cli): handle errors", "v0.1.1", "Fixes"),
            ("feat(api): new tool", "v0.2.0", "Features"),
            ("docs!: remove option", "v0.2.0", "Breaking changes"),
            ("refactor: rename\n\nBREAKING CHANGE: use new key", "v0.2.0", "Breaking changes"),
        ]:
            with self.subTest(message=msg):
                self.git("checkout", "-q", "--detach", "v0.1.0")
                self.commit(msg)
                plan = candidate(self.repo)
                self.assertEqual(plan["tag"], version)
                self.assertIn(heading, plan["notes"])

    def test_mixed_and_duplicate(self):
        self.git("tag", "v0.1.0")
        self.commit("fix: first change")
        self.commit("feat: second change")
        self.assertEqual(candidate(self.repo)["tag"], "v0.2.0")
        self.git("tag", "v0.2.0")
        self.git("checkout", "-q", "--detach", "v0.1.0")
        self.commit("feat: conflicting release")
        with self.assertRaises(ValueError):
            candidate(self.repo)
