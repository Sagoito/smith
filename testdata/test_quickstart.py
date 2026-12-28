"""Rehearse the trusted README quickstart from the repository root."""
import os
from pathlib import Path
import subprocess
import tempfile
import unittest


class QuickstartTest(unittest.TestCase):
    def test_local_cli(self):
        readme = Path("README.md").read_text()
        quickstart = readme.split("## Try it", 1)[1].split("```sh\n", 1)[1].split("```", 1)[0]
        with tempfile.TemporaryDirectory() as tmp:
            result = subprocess.run(
                ["sh", "-e", "-c", quickstart], env=dict(os.environ, TMPDIR=tmp),
                text=True, stdout=subprocess.PIPE, check=True,
            )
        version, usage = result.stdout.split("\n", 1)
        self.assertEqual(version, "smith dev (unknown)")
        self.assertTrue(usage.startswith("Usage: smith version"))
        for command in ("doctor", "run", "show", "resume"):
            self.assertIn("smith " + command, usage)


if __name__ == "__main__":
    unittest.main()
