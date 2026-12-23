"""Preview or send one sanitized Smith run summary to Grafana Cloud Logs."""
import argparse
import base64
import http.client
import json
import os
from pathlib import Path
import re
import time
from urllib.parse import urlsplit

STAGES = ("assessment", "implementation", "review")
OUTCOMES = ("completed", "failed", "needs_review", "timed_out", "declined", "interrupted")


def number(value):
    if type(value) is not int or not 0 <= value < 2**63:
        raise ValueError("invalid measurement")
    return value


def summary(report, variant):
    if variant not in ("baseline", "handoff"):
        raise ValueError("invalid variant")
    outcome = report["Outcome"]
    if outcome not in OUTCOMES:
        raise ValueError("expected a terminal outcome")
    result = dict(variant=variant, outcome=outcome,
                  active_ms=number(report["ActiveElapsed"]) // 1_000_000)
    replay = [check.get("Elapsed") for check in report.get("Checks") or []
              if re.fullmatch(r"[1-9][0-9]*-(original-(base|production)|added-(base|candidate))", check["ID"])]
    if replay and None not in replay:
        result["replay_checks"] = len(replay)
        result["replay_ms"] = sum(map(number, replay)) // 1_000_000
    attempts = report.get("Attempts") or []
    if any(a["Stage"] not in STAGES for a in attempts):
        raise ValueError("unknown stage")
    for stage in STAGES:
        group = [a for a in attempts if a["Stage"] == stage]
        result[stage + "_calls"] = sum(number(a["Calls"]) for a in group)
        result[stage + "_ms"] = sum(number(a["Elapsed"]) for a in group) // 1_000_000
    for key in ("input_tokens", "cached_input_tokens", "output_tokens"):
        counts = [(a.get("Tokens") or {}).get(key) for a in attempts]
        if counts and None not in counts:
            result[key] = sum(map(number, counts))
    return result


def send(line):
    url = urlsplit(os.environ["SMITH_LOKI_URL"])
    if (url.scheme != "https" or not re.fullmatch(r"[a-z0-9.-]+\.grafana\.net", url.netloc)
            or url.path != "/loki/api/v1/push" or url.query or url.fragment):
        raise ValueError("expected Grafana Cloud Logs push URL")
    auth = os.environ["SMITH_LOKI_USER"] + ":" + os.environ["SMITH_LOKI_TOKEN"]
    headers = {"Authorization": "Basic " + base64.b64encode(auth.encode()).decode(),
               "Content-Type": "application/json"}
    payload = {"streams": [{"stream": {"service_name": "smith", "event": "run_summary"},
                            "values": [[str(time.time_ns()), line]]}]}
    conn = http.client.HTTPSConnection(url.netloc, timeout=10)
    try:
        conn.request("POST", url.path, json.dumps(payload), headers)
        status = conn.getresponse().status
        if status != 204:
            raise ValueError("unexpected Loki response")
    finally:
        conn.close()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("report", type=Path)
    parser.add_argument("--variant", choices=("baseline", "handoff"), required=True)
    parser.add_argument("--send", action="store_true")
    args = parser.parse_args()
    try:
        line = json.dumps(summary(json.loads(args.report.read_bytes()), args.variant))
    except (OSError, ValueError, TypeError, KeyError, AttributeError):
        parser.error("expected a completed run report with active duration and valid measurements")
    print(line, flush=True)
    if args.send:
        try:
            send(line)
        except (KeyError, ValueError, OSError, http.client.HTTPException):
            parser.error("delivery unconfirmed. Check Loki settings and recent events before retrying")


if __name__ == "__main__":
    main()
