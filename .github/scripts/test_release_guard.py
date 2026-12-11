import subprocess
import tempfile
import unittest

from release_guard import category, validate


class ReleaseGuardTest(unittest.TestCase):
    def setUp(self):
        repo = tempfile.TemporaryDirectory()
        self.addCleanup(repo.cleanup)
        self.repo = repo.name
        self.git("init", "--quiet")
        self.git("commit", "--allow-empty", "--no-gpg-sign", "-m", "stable base")
        self.stable = self.git("rev-parse", "HEAD")
        self.git("update-ref", "refs/remotes/origin/main", self.stable)
        self.git("tag", "v1.0.0")
        self.git("commit", "--allow-empty", "--no-gpg-sign", "-m", "candidate")
        self.candidate = self.git("rev-parse", "HEAD")
        self.git("tag", "--no-sign", "-a", "v1.0.0-rc.1", "-m", "candidate")
        self.git("tag", "v1.0.1")

    def git(self, *args):
        return subprocess.check_output(
            ["git", "-C", self.repo, "-c", "user.name=Fixture",
             "-c", "user.email=fixture@example.invalid", *args], text=True,
        ).strip()

    def authorize(self, **overrides):
        args = {
            "repo": self.repo, "event": "push", "ref": "refs/tags/v1.0.0-rc.1",
            "expected": self.candidate, "built": self.candidate, "channel": "github",
            "authorization": f"v1.0.0-rc.1 {self.candidate} github",
        }
        return validate(**(args | overrides))

    def test_semver(self):
        self.assertEqual(category("0.0.0-snapshot.012abc-dirty"), "snapshot")
        self.assertEqual(category("v1.2.3-rc.1+build.007"), "prerelease")
        self.assertEqual(category("v1.2.3+build.007"), "stable")
        for version in ("vv1.0.0", "v1.0", "v01.0.0", "v1.0.0-rc.01", "v1.0.0-rc..1", "v1.0.0+"):
            with self.subTest(version=version), self.assertRaises(ValueError):
                category(version)

    def test_authorized_annotated_candidate_and_lightweight_stable(self):
        self.assertNotEqual(self.git("rev-parse", "refs/tags/v1.0.0-rc.1"), self.candidate)
        self.assertEqual(self.authorize(), "prerelease")
        self.git("checkout", "--quiet", "--detach", self.stable)
        self.assertEqual(self.authorize(
            ref="refs/tags/v1.0.0", expected=self.stable, built=self.stable,
            authorization=f"v1.0.0 {self.stable} github",
        ), "stable")

    def test_refusals(self):
        cases = [
            ("invalid SemVer", {"ref": "refs/tags/v1.0"}),
            ("built commit differ", {"built": self.stable}),
            ("built commit differ", {"ref": "refs/tags/v1.0.0"}),
            ("missing or different", {"authorization": None}),
            ("missing or different", {"authorization": f"v1.0.0-rc.1 {self.stable} github"}),
            ("missing or different", {"authorization": f"v1.0.0-rc.2 {self.candidate} github"}),
            ("version tag event", {"ref": "refs/heads/dev"}),
            ("version tag event", {"event": "pull_request"}),
            ("stable Homebrew channel", {"channel": "homebrew-stable"}),
            ("snapshots cannot be published", {"ref": "refs/tags/v0.0.0-snapshot.abc"}),
            ("tip of origin/main", {"ref": "refs/tags/v1.0.1",
                                    "authorization": f"v1.0.1 {self.candidate} github"}),
        ]
        for message, overrides in cases:
            with self.subTest(overrides=overrides), self.assertRaisesRegex(ValueError, message):
                self.authorize(**overrides)

    def test_checkout_mismatch(self):
        self.git("checkout", "--quiet", "--detach", self.stable)
        with self.assertRaisesRegex(ValueError, "checkout and built commit differ"):
            self.authorize()


if __name__ == "__main__":
    unittest.main()
