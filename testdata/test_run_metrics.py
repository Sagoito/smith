import json
from unittest import TestCase, main, mock

import run_metrics as metrics


class MetricsTest(TestCase):
    def setUp(self):
        self.report = dict(Outcome="needs_review", ActiveElapsed=2345678, Story="PRIVATE",
                           Attempts=[dict(Stage="assessment", Calls=1, Elapsed=1234567,
                                          Assignment="PRIVATE", Tokens=dict(input_tokens=0))])

    def test_numeric_fields(self):
        row = metrics.summary(self.report, "baseline")
        self.assertEqual((row["active_ms"], row["assessment_ms"], row["input_tokens"]), (2, 1, 0))
        self.assertNotIn("output_tokens", row)
        self.assertNotIn("PRIVATE", json.dumps(row))
        self.report["Attempts"].append(dict(Stage="assessment", Calls=1, Elapsed=1234567))
        row = metrics.summary(self.report, "handoff")
        self.assertNotIn("input_tokens", row)
        self.assertEqual(row["assessment_calls"], 2)

    def test_replay_time(self):
        checks = [dict(ID="1-added-base", Elapsed=1500000, Diagnostic="PRIVATE", Exit=1),
                  dict(ID="1-original-base", Elapsed=1500000),
                  dict(ID="1-verify", Elapsed=5000000)]
        self.report["Checks"] = checks
        row = metrics.summary(self.report, "baseline")
        self.assertEqual((row["replay_checks"], row["replay_ms"]), (2, 3))
        self.assertNotIn("PRIVATE", json.dumps(row))
        checks[0]["Elapsed"] = -1
        with self.assertRaises(ValueError):
            metrics.summary(self.report, "baseline")
        del checks[0]["Elapsed"]
        self.assertNotIn("replay_ms", metrics.summary(self.report, "baseline"))

    def test_invalid(self):
        for field, value in (("Outcome", "running"), ("Outcome", "needs_clarification"),
                             ("ActiveElapsed", "PRIVATE"), ("ActiveElapsed", -1)):
            with self.assertRaises(ValueError):
                metrics.summary({**self.report, field: value}, "baseline")

    @mock.patch("run_metrics.send")
    @mock.patch("builtins.print")
    def test_default_offline(self, output, send):
        with mock.patch("sys.argv", ["metrics", "report", "--variant", "baseline"]), \
                mock.patch("pathlib.Path.read_bytes", return_value=json.dumps(self.report).encode()):
            metrics.main()
        send.assert_not_called()
        self.assertNotIn("PRIVATE", str(output.call_args))

    @mock.patch.dict("os.environ", SMITH_LOKI_USER="123", SMITH_LOKI_TOKEN="fake",
                     SMITH_LOKI_URL="https://logs.example.grafana.net/loki/api/v1/push")
    @mock.patch("http.client.HTTPSConnection")
    def test_push(self, client):
        conn = client.return_value
        conn.getresponse.return_value.status = 204
        line = json.dumps(metrics.summary(self.report, "baseline"))
        metrics.send(line)
        args = conn.request.call_args[0]
        self.assertEqual(args[:2], ("POST", "/loki/api/v1/push"))
        self.assertEqual(json.loads(args[2])["streams"][0]["values"][0][1], line)
        conn.getresponse.return_value.status = 302
        with self.assertRaises(ValueError):
            metrics.send(line)
        with mock.patch.dict("os.environ", SMITH_LOKI_URL="https://example.org/loki/api/v1/push"):
            with self.assertRaises(ValueError):
                metrics.send(line)
        self.assertEqual(client.call_count, 2)


if __name__ == "__main__":
    main()
