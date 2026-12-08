import pathlib
import tempfile
import unittest

from coverage_gate import MODULE, combine, read_profile, summarize


class CoverageGateTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.file = pathlib.Path(self.temp.name) / "coverage.out"

    def profile(self, lines):
        self.file.write_text("\n".join(lines) + "\n", encoding="utf-8")
        return read_profile(self.file)

    def test_union(self):
        a = MODULE + "internal/dbpool/pool.go"
        b = MODULE + "internal/workers/pool.go"
        root = self.profile(["mode: set", f"{a}:1.1,2.1 3 0", f"{b}:1.1,2.1 7 1"])
        integration = self.profile(["mode: set", f"{a}:1.1,2.1 3 1"])
        self.assertEqual(summarize(root)["percent"], 70)
        result = summarize(combine(root, integration, integration))
        self.assertEqual(result["covered"], 10)
        self.assertEqual(result["total"], 10)
        self.assertEqual(result["percent"], 100)

    def test_empty_go_blocks(self):
        a = MODULE + "internal/p.go"
        root = self.profile(["mode: set", f"{a}:1.1,2.1 3 1", f"{a}:3.1,3.1 0 0"])
        self.assertEqual(summarize(root)["percent"], 100)
        self.assertEqual(summarize(root)["total"], 3)

    def test_source_mismatch(self):
        a = (MODULE + "internal/p.go", 1, 1, 2, 1)
        with self.assertRaises(ValueError):
            combine({a: (3, 0)}, {a: (4, 1)})
        with self.assertRaises(ValueError):
            combine({a: (3, 0)}, {(a[0], 1, 1, 3, 1): (3, 1)})

    def test_invalid_profiles(self):
        a = MODULE + "internal/p.go"
        line = f"{a}:1.1,2.1 3 1"
        for lines in [
            ["mode: count", line], ["mode: set"], ["mode: set", line, line],
            ["mode: set", "unexpected"], ["mode: set", "other.go:1.1,2.1 1 1"],
            ["mode: set", f"{a}:2.1,1.1 3 1"], ["mode: set", f"{a}:1.1,1.1 3 1"],
            ["mode: set", f"{a}:1.1,2.1 3 2"],
        ]:
            with self.subTest(lines=lines), self.assertRaises(ValueError):
                self.profile(lines)


if __name__ == "__main__":
    unittest.main()
