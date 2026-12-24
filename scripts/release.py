"""GitHub release operations for a verified public main push only."""
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import sys

MANIFEST = ".release-please-manifest.json"
BRANCH = "release-please--branches--main"
PENDING = "autorelease: pending"
TAGGED = "autorelease: tagged"
BOT = "github-actions[bot]"


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def api(path, method="GET", data=None):
    command = ["gh", "api", "--method", method, "repos/Sagoito/smith" + path]
    if path == "/releases?per_page=100":
        command.extend(["--paginate", "--slurp"])
        pages = json.loads(subprocess.check_output(command, text=True))
        return [release for page in pages for release in page]
    if data is not None:
        command.extend(["--input", "-"])
    result = subprocess.run(command, input=json.dumps(data) if data else None,
                            text=True, capture_output=True, check=True)
    return json.loads(result.stdout or "null")


def current(sha):
    repo = api("")
    require(repo.get("full_name") == "Sagoito/smith" and repo.get("visibility") == "public",
            "Expected the public Sagoito/smith repository")
    require(api("/git/ref/heads/main")["object"]["sha"] == sha, "Stale push")


def version(value):
    parts = value.split(".")
    require(len(parts) == 3 and all(re.fullmatch("0|[1-9][0-9]*", p) for p in parts),
            "Expected bare stable SemVer")
    return tuple(map(int, parts))


def proposal(sha, old, new, paths):
    current(sha)
    pulls = api(f"/commits/{sha}/pulls")
    if old == new:
        require(not any(p["head"]["ref"] == BRANCH for p in pulls),
                "Release merge without a version change")
        return None
    require(version(new) > version(old) and (old != "0.0.0" or new == "0.1.0"),
            "Unexpected version change")
    require(set(paths) == {MANIFEST, "CHANGELOG.md"}, "Unexpected release changes")
    require(len(pulls) == 1, "Expected a unique release proposal")
    number = pulls[0]["number"]
    pr = api(f"/pulls/{number}")
    labels = {label["name"] for label in pr["labels"]}
    require(pr["merged"] and pr["merge_commit_sha"] == sha
            and pr["merged_by"]["type"] == "User"
            and pr["base"]["ref"] == "main" and pr["head"]["ref"] == BRANCH
            and pr["head"]["repo"]["full_name"] == "Sagoito/smith"
            and pr["user"]["login"] == BOT and pr["title"] == "chore(main): release " + new
            and labels.intersection({PENDING, TAGGED}), "Unrecognized release merge")
    return number, labels


def digests(directory, tag):
    names = {f"smith_{tag}_{os_name}_{arch}.tar.gz"
             for os_name in ("linux", "darwin") for arch in ("amd64", "arm64")}
    require({p.name for p in directory.iterdir()} == names | {"SHA256SUMS"},
            "Unexpected artifact contents")
    hashes = {p.name: hashlib.sha256(p.read_bytes()).hexdigest() for p in directory.iterdir()}
    lines = (directory / "SHA256SUMS").read_text().splitlines()
    require(sorted(lines) == sorted(f"{hashes[n]}  {n}" for n in names), "Checksum mismatch")
    return hashes


def check_tag(tag, sha):
    ref = "refs/tags/" + tag
    matches = [r for r in api("/git/matching-refs/tags/" + tag) if r["ref"] == ref]
    if not matches:
        return False
    target = matches[0]["object"]
    require(len(matches) == 1 and target["type"] == "commit" and target["sha"] == sha,
            "Conflicting or annotated tag. Inspect manually.")
    return True


def lookup(tag):
    matches = [r for r in api("/releases?per_page=100") if r["tag_name"] == tag]
    require(len(matches) <= 1, "Ambiguous releases")
    return matches[0] if matches else None


def select_artifact(tag, sha, run_id, candidate):
    release = lookup(tag)
    if release and release["draft"]:
        marker = re.search(r"<!-- artifact ([0-9]+) -->$", release["body"])
        require(marker and release["target_commitish"] == sha and release["author"]["login"] == BOT,
                "Unrecognized draft")
        candidate = marker[1]
    require(candidate.isdecimal(), "Missing artifact ID")
    artifact = api("/actions/artifacts/" + candidate)
    run = artifact["workflow_run"]
    require(not artifact["expired"] and str(run["id"]) == run_id and run["head_sha"] == sha
            and artifact["name"].startswith(f"smith-{sha}-"), "Expired or unrelated bundle")
    return candidate


def find_release(tag, sha, notes, hashes):
    release = lookup(tag)
    if not release:
        return None, set()
    body = release["body"]
    if not release["draft"]:
        # Another complete attempt may have produced identical verified bytes.
        body = re.sub(r"<!-- artifact [0-9]+ -->$", "", body)
        notes = re.sub(r"<!-- artifact [0-9]+ -->$", "", notes)
    require(release["target_commitish"] == sha
            and body == notes and release["author"]["login"] == BOT
            and not release["prerelease"], "Conflicting release")
    found = set()
    for asset in release["assets"]:
        name = asset["name"]
        require(name in hashes and name not in found and asset["state"] == "uploaded"
                and asset["digest"] == "sha256:" + hashes[name], "Conflicting asset " + name)
        found.add(name)
    return release, found


def upload(tag, path):
    subprocess.run(["gh", "release", "upload", tag, str(path),
                    "--repo", "Sagoito/smith"], check=True)


def recheck_draft(tag, sha, notes, hashes, expected_id):
    current(sha)
    require(check_tag(tag, sha), "Missing tag")
    draft, existing = find_release(tag, sha, notes, hashes)
    require(draft and draft["draft"] and draft["id"] == expected_id, "Draft changed")
    return existing


def publish(sha, tag, number, labels, notes, directory):
    hashes = digests(directory, tag)
    current(sha)
    tagged = check_tag(tag, sha)
    release, found = find_release(tag, sha, notes, hashes)
    require(not release or tagged, "Existing release without its tag")
    if not release or release["draft"]:
        require(PENDING in labels, "Proposal is no longer pending")
    if not tagged:
        current(sha)
        api("/git/refs", "POST", {"ref": "refs/tags/" + tag, "sha": sha})
    if not release:
        current(sha)
        require(check_tag(tag, sha), "Missing tag")
        api("/releases", "POST", {"tag_name": tag, "target_commitish": sha,
                                  "name": tag, "body": notes, "draft": True})
        release, found = find_release(tag, sha, notes, hashes)
    require(release, "Missing release")
    if release["draft"]:
        for name in sorted(hashes.keys() - found):
            existing = recheck_draft(tag, sha, notes, hashes, release["id"])
            require(name not in existing, "Unexpected upload")
            upload(tag, directory / name)
        found = recheck_draft(tag, sha, notes, hashes, release["id"])
        require(found == hashes.keys(), "Incomplete draft")
        api("/releases/" + str(release["id"]), "PATCH", {"draft": False})
    release, found = find_release(tag, sha, notes, hashes)
    require(release and not release["draft"] and found == hashes.keys()
            and check_tag(tag, sha), "Incomplete publication")
    if TAGGED not in labels:
        current(sha)
        api(f"/issues/{number}/labels", "POST", {"labels": [TAGGED]})
    if PENDING in labels:
        current(sha)
        api(f"/issues/{number}/labels/autorelease%3A%20pending", "DELETE")


def git(*args):
    return subprocess.check_output(["git", *args], text=True).strip()


def verified(run, jobs, sha, attempt):
    require(run["head_sha"] == sha and run["head_branch"] == "main"
            and run["event"] == "push" and run["run_attempt"] == attempt
            and run["path"] == ".github/workflows/verify.yml"
            and run["repository"]["full_name"] == "Sagoito/smith", "Unexpected Verify run")
    for name in ("quality", "tests", "security", "build-linux", "build-macos", "acceptance", "verify"):
        require([j["conclusion"] for j in jobs if j["name"] == name] == ["success"],
                "Missing successful job " + name)


def main(mode):
    env = os.environ
    sha = env["GITHUB_SHA"]
    require(env["GITHUB_REPOSITORY"] == "Sagoito/smith" and env["GITHUB_EVENT_NAME"] == "push"
            and env["GITHUB_REF"] == "refs/heads/main" and env["GH_TOKEN"]
            and env["RELEASE_ENABLED"] == "true" and git("rev-parse", "HEAD") == sha,
            "Unauthorized release context")
    old = "0.0.0"
    if git("ls-tree", "--name-only", sha + "^", MANIFEST):
        old = json.loads(git("show", sha + "^:" + MANIFEST))["."]
    new = json.loads(Path(MANIFEST).read_text())["."]
    paths = git("diff", "--name-only", sha + "^", sha).splitlines()
    decision = proposal(sha, old, new, paths)
    if mode == "plan":
        path = "/actions/runs/" + env["GITHUB_RUN_ID"]
        attempt = env["GITHUB_RUN_ATTEMPT"]
        verified(api(path), api(path + "/attempts/" + attempt + "/jobs")["jobs"], sha, int(attempt))
        with open(env["GITHUB_OUTPUT"], "a") as out:
            print("tag=" + ("v" + new if decision else ""), file=out)
    elif mode == "propose":
        require(not decision, "Expected ordinary push")
    elif mode == "select":
        require(decision and "v" + new == env["TAG"], "Unexpected release target")
        artifact = select_artifact(env["TAG"], sha, env["GITHUB_RUN_ID"], env["ARTIFACT_ID"])
        with open(env["GITHUB_OUTPUT"], "a") as out:
            print("artifact=" + artifact, file=out)
    elif mode == "publish":
        require(decision and "v" + new == env["TAG"], "Unexpected release target")
        changelog = Path("CHANGELOG.md").read_text()
        require(re.search(r"^## \[?" + re.escape(new) + r"\b", changelog, re.M),
                "Missing changelog entry")
        entry = changelog.split("## ", 1)[1]
        entry = entry.split("\n## ", 1)[0].strip()
        require(re.match(r"\[?" + re.escape(new) + r"\b", entry), "Stale changelog")
        notes = "## " + entry + "\n\n<!-- artifact " + env["ARTIFACT_ID"] + " -->"
        publish(sha, env["TAG"], *decision, notes, Path("assets"))
    else:
        raise ValueError(mode)


if __name__ == "__main__":
    main(sys.argv[1])
