"""GitHub release operations for a verified public main push only."""
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import sys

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
    tip = api("/git/ref/heads/main")["object"]["sha"]
    if tip != sha:
        # A newer push may have queued while this revision was being verified.
        require(api(f"/compare/{sha}...{tip}")["status"] == "ahead", "Revision outside main")


def release_tag():
    require(git("rev-parse", "--is-shallow-repository") == "false", "Incomplete history")
    count = git("rev-list", "--count", "HEAD")
    require(re.fullmatch(r"[1-9][0-9]*", count), "Invalid revision count")
    return "v0.1." + count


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


def find_release(tag, sha, notes, hashes, release_id=None):
    # The paginated list may lag a write. Follow the exact release once
    # its identity is known, including when checking newly uploaded assets.
    release = lookup(tag) if release_id is None else api(f"/releases/{release_id}")
    if not release:
        return None, set()
    body = release["body"]
    if not release["draft"]:
        # Another complete attempt may have produced identical verified bytes.
        body = re.sub(r"<!-- artifact [0-9]+ -->$", "", body)
        notes = re.sub(r"<!-- artifact [0-9]+ -->$", "", notes)
    require(release["tag_name"] == tag and release["target_commitish"] == sha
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
    draft, existing = find_release(tag, sha, notes, hashes, expected_id)
    require(draft and draft["draft"] and draft["id"] == expected_id, "Draft changed")
    return existing


def publish(sha, tag, notes, directory):
    hashes = digests(directory, tag)
    current(sha)
    tagged = check_tag(tag, sha)
    release, found = find_release(tag, sha, notes, hashes)
    require(not release or tagged, "Existing release without its tag")
    if not tagged:
        current(sha)
        api("/git/refs", "POST", {"ref": "refs/tags/" + tag, "sha": sha})
    if not release:
        current(sha)
        require(check_tag(tag, sha), "Missing tag")
        created = api("/releases", "POST", {"tag_name": tag, "target_commitish": sha,
                                           "name": tag, "body": notes, "draft": True})
        release, found = find_release(tag, sha, notes, hashes, created["id"])
        require(release and release["id"] == created["id"] and release["draft"], "Unexpected draft")
    require(release, "Missing release")
    if release["draft"]:
        for name in sorted(hashes.keys() - found):
            existing = recheck_draft(tag, sha, notes, hashes, release["id"])
            require(name not in existing, "Unexpected upload")
            upload(tag, directory / name)
        found = recheck_draft(tag, sha, notes, hashes, release["id"])
        require(found == hashes.keys(), "Incomplete draft")
        # A delayed run or retry must not displace a newer published build.
        newer = any(int(match[1]) > int(tag.rsplit(".", 1)[1])
                    for item in api("/releases?per_page=100")
                    if not item["draft"] and not item["prerelease"]
                    and (match := re.fullmatch(r"v0\.1\.([0-9]+)", item["tag_name"])))
        api("/releases/" + str(release["id"]), "PATCH",
            {"draft": False, "make_latest": "false" if newer else "true"})
    release, found = find_release(tag, sha, notes, hashes, release["id"])
    require(release and not release["draft"] and found == hashes.keys()
            and check_tag(tag, sha), "Incomplete publication")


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
    current(sha)
    tag = release_tag()
    if mode in ("plan", "publish"):
        path = "/actions/runs/" + env["GITHUB_RUN_ID"]
        attempt = env["GITHUB_RUN_ATTEMPT"]
        verified(api(path), api(path + "/attempts/" + attempt + "/jobs")["jobs"], sha, int(attempt))
    if mode == "plan":
        with open(env["GITHUB_OUTPUT"], "a") as out:
            print("tag=" + tag, file=out)
        return
    require(tag == env["TAG"], "Unexpected release target")
    artifact = select_artifact(tag, sha, env["GITHUB_RUN_ID"], env["ARTIFACT_ID"])
    if mode == "select":
        with open(env["GITHUB_OUTPUT"], "a") as out:
            print("artifact=" + artifact, file=out)
    elif mode == "publish":
        notes = f"Verified Smith build from https://github.com/Sagoito/smith/commit/{sha}\n\n<!-- artifact {artifact} -->"
        publish(sha, tag, notes, Path("assets"))
    else:
        raise ValueError(mode)


if __name__ == "__main__":
    main(sys.argv[1])
