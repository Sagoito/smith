"""Offline GitHub state and failure injection for the publication script."""
import hashlib
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import release as r


class ReleaseTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.directory = Path(tmp.name)
        self.sha = "a" * 40
        self.tag = "v0.1.0"
        self.labels = {r.PENDING}
        self.repo = dict(private=False, full_name="Sagoito/smith", visibility="public")
        self.refs = []
        self.releases = []
        self.writes = []
        self.paths = [r.MANIFEST, "CHANGELOG.md"]
        self.pr = dict(merged=True, merge_commit_sha=self.sha, merged_by=dict(type="User"),
                       base=dict(ref="main"), head=dict(ref=r.BRANCH, repo=dict(full_name="Sagoito/smith")),
                       user=dict(login=r.BOT), title="chore(main): release 0.1.0",
                       labels=[dict(name=r.PENDING)])
        self.pulls = [dict(number=7, head=self.pr["head"])]
        for name in ("api", "upload"):
            mock = patch.object(r, name, getattr(self, name))
            mock.start()
            self.addCleanup(mock.stop)
        lines = []
        for os_name in ("darwin", "linux"):
            for arch in ("amd64", "arm64"):
                path = self.directory / f"smith_{self.tag}_{os_name}_{arch}.tar.gz"
                path.write_bytes(b"fixture")
                lines.append(hashlib.sha256(path.read_bytes()).hexdigest() + "  " + path.name)
        (self.directory / "SHA256SUMS").write_text("\n".join(lines) + "\n")

    def api(self, path, method="GET", data=None):
        if method == "GET":
            self.pr["labels"] = [dict(name=name) for name in self.labels]
            if path == "/actions/artifacts/13":
                return dict(expired=False, name=f"smith-{self.sha}-1",
                            workflow_run=dict(id=42, head_sha=self.sha))
            return {"": self.repo, "/git/ref/heads/main": dict(object=dict(sha=self.sha)),
                    "/git/matching-refs/tags/" + self.tag: self.refs,
                    "/releases?per_page=100": self.releases,
                    f"/commits/{self.sha}/pulls": self.pulls, "/pulls/7": self.pr}[path]
        self.writes.append(path)
        if path == "/git/refs":
            self.refs.append(dict(ref=data["ref"], object=dict(type="commit", sha=data["sha"])))
        elif path == "/releases":
            self.releases.append(dict(**data, assets=[], id=1, prerelease=False, author=dict(login=r.BOT)))
        elif path == "/releases/1":
            self.releases[0].update(data)
        elif path == "/issues/7/labels":
            self.labels.update(data["labels"])
        elif path == "/issues/7/labels/autorelease%3A%20pending":
            self.labels.remove(r.PENDING)
        else:
            self.fail(path)

    def upload(self, tag, path):
        self.assertEqual(tag, self.tag)
        self.writes.append(path.name)
        digest = hashlib.sha256(path.read_bytes()).hexdigest()
        self.releases[0]["assets"].append(dict(name=path.name, digest="sha256:" + digest,
                                               state="uploaded"))
        if len(self.releases[0]["assets"]) == 2 and getattr(self, "interrupt", False):
            raise TimeoutError("lost response")

    def publish(self):
        r.publish(self.sha, self.tag, 7, self.labels, "notes", self.directory)

    def test_partial_and_duplicate(self):
        self.interrupt = True
        with self.assertRaises(TimeoutError):
            self.publish()
        self.assertTrue(self.releases[0]["draft"])
        self.publish()
        self.assertEqual(len(self.releases), 1)
        self.assertEqual(len(self.releases[0]["assets"]), 5)
        self.assertFalse(self.releases[0]["draft"])
        self.assertEqual(self.labels, {r.TAGGED})
        self.writes.clear()
        self.publish()
        self.assertEqual(self.writes, [])

    def test_conflict(self):
        self.interrupt = True
        with self.assertRaises(TimeoutError):
            self.publish()
        self.writes.clear()
        self.releases[0]["assets"][0]["digest"] = "wrong"
        with self.assertRaises(RuntimeError):
            self.publish()
        self.refs[0]["object"]["sha"] = "wrong"
        with self.assertRaisesRegex(RuntimeError, "tag"):
            self.publish()
        self.assertEqual(self.writes, [])

    def test_verification(self):
        run = dict(head_sha=self.sha, head_branch="main", event="push", run_attempt=1,
                   path=".github/workflows/verify.yml", repository=dict(full_name="Sagoito/smith"))
        jobs = [dict(name=name, conclusion="success") for name in
                "quality tests security build-linux build-macos acceptance verify".split()]
        r.verified(run, jobs, self.sha, 1)
        for key, value in [("event", "pull_request"), ("head_sha", "wrong"), ("run_attempt", 2)]:
            with patch.dict(run, {key: value}), self.assertRaises(RuntimeError):
                r.verified(run, jobs, self.sha, 1)
        for job in jobs:
            with patch.dict(job, conclusion="skipped"), self.assertRaises(RuntimeError):
                r.verified(run, jobs, self.sha, 1)

    def test_publisher_entry_point(self):
        env = dict(GITHUB_REPOSITORY="Sagoito/smith", GITHUB_EVENT_NAME="push",
                   GITHUB_REF="refs/heads/main", GH_TOKEN="fixture", RELEASE_ENABLED="true",
                   GITHUB_SHA=self.sha, GITHUB_RUN_ID="42", ARTIFACT_ID="13", TAG=self.tag,
                   GITHUB_OUTPUT=str(self.directory / "result"))
        def git(command, *args):
            return {"rev-parse": self.sha, "ls-tree": r.MANIFEST,
                    "show": '{".":"0.0.0"}', "diff": "\n".join(self.paths)}[command]

        def content(path):
            if path.name == r.MANIFEST:
                return '{".":"0.1.0"}'
            if path.name == "CHANGELOG.md":
                return "# Changelog\n\n## 0.1.0 (2026-01-01)\n\n* First release"
            return path.read_bytes().decode()

        output = self.directory / "result"
        with patch.dict(r.os.environ, env), patch.object(r, "git", git), \
                patch.object(Path, "read_text", content), \
                patch.object(r, "Path", lambda name: self.directory if name == "assets" else Path(name)):
            for key, value in [("GITHUB_EVENT_NAME", "pull_request"), ("RELEASE_ENABLED", "false"),
                               ("GH_TOKEN", ""), ("GITHUB_REF", "refs/heads/feature")]:
                with patch.dict(r.os.environ, {key: value}), self.assertRaises(RuntimeError):
                    r.main("publish")
            self.assertEqual(self.writes, [])
            self.interrupt = True
            with self.assertRaises(TimeoutError):
                r.main("publish")
            r.os.environ["ARTIFACT_ID"] = "14"
            r.main("select")
            self.assertEqual(output.read_text(), "artifact=13\n")
            output.unlink()
            r.os.environ["ARTIFACT_ID"] = "13"
            r.main("publish")
            self.writes.clear()
            r.os.environ["ARTIFACT_ID"] = "14"
            r.main("publish")
            self.assertEqual(self.writes, [])

    def test_public_release_policy(self):
        r.current(self.sha)
        for changes in (dict(visibility="private"), dict(visibility="internal"),
                        dict(visibility=None), dict(full_name="other/smith")):
            with self.subTest(changes=changes), patch.dict(self.repo, changes), \
                    self.assertRaisesRegex(RuntimeError, "public"):
                self.publish()
        self.assertEqual(self.writes, [])

    def test_authority(self):
        with patch.object(r, "api", side_effect=PermissionError):
            with self.assertRaises(PermissionError):
                self.publish()
        with self.assertRaisesRegex(RuntimeError, "Stale"):
            r.proposal("old", "0.0.0", "0.1.0", self.paths)
        self.assertEqual(r.proposal(self.sha, "0.0.0", "0.1.0", self.paths)[0], 7)
        for key, value in [("merge_commit_sha", "wrong"), ("user", dict(login="other")),
                           ("merged_by", dict(type="Bot")), ("title", "bogus")]:
            with patch.dict(self.pr, {key: value}), self.assertRaises(RuntimeError):
                r.proposal(self.sha, "0.0.0", "0.1.0", self.paths)
        self.pulls *= 2
        with self.assertRaises(RuntimeError):
            r.proposal(self.sha, "0.0.0", "0.1.0", self.paths)
        self.pulls.clear()
        self.assertIsNone(r.proposal(self.sha, "0.1.0", "0.1.0", ["main.go"]))
        self.assertEqual(self.writes, [])


if __name__ == "__main__":
    unittest.main()
