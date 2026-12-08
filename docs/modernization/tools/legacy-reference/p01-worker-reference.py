"""Characterize the pinned IBSng wrapper on synthetic, in-memory jobs."""
import ast
import copy
import subprocess
import threading
from types import SimpleNamespace
import unittest


BASELINE = "3a3d56c8f2b619b12901ca5d71a93899a14a0ccf"
PATH = "core/threadpool/twrapper.py"


class WorkerReference(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        source = subprocess.check_output(["git", "show", f"{BASELINE}:{PATH}"], text=True)
        tree = ast.parse(source, PATH)
        wrapper, = (node for node in tree.body if isinstance(node, ast.ClassDef))
        if wrapper.name != "ThreadPoolWrapper":
            raise ValueError("unexpected legacy wrapper declaration")
        cls.code = compile(ast.Module(body=[wrapper], type_ignores=[]), PATH, "exec")

    def setUp(self):
        self.admitted = []
        self.clock = 100
        pool = SimpleNamespace(runThread=lambda wrapper, task, args: self.admitted.append((task, args)))
        env = {
            "threading": threading,
            "copy": copy,
            "time": SimpleNamespace(time=lambda: self.clock),
            "long": int,
            "threadpool": SimpleNamespace(getThreadPool=lambda: pool),
        }
        exec(self.code, env)
        self.wrapper = env["ThreadPoolWrapper"](1, "server")

    def test_limit_one_admits_two(self):
        self.wrapper.runThread("first", [])
        self.wrapper.runThread("second", [])
        self.wrapper.runThread("third", [])
        self.assertEqual(self.wrapper.getName(), "server")
        self.assertEqual(self.admitted, [("first", []), ("second", [])])
        self.assertEqual(self.wrapper.getQueue(), [["third", [], 100]])

    def test_release_uses_fifo_and_snapshot_is_shallow(self):
        for task in ["first", "second", "third", "fourth"]:
            self.wrapper.runThread(task, [task])
            self.clock += 1
        snapshot = self.wrapper.getQueue()
        self.assertEqual([(job[0], job[2]) for job in snapshot], [("third", 102), ("fourth", 103)])
        snapshot.pop()
        self.assertEqual(len(self.wrapper.getQueue()), 2)
        self.wrapper.threadReleased()
        self.wrapper.threadReleased()
        self.assertEqual([task for task, _ in self.admitted], ["first", "second", "third", "fourth"])
        self.assertEqual(self.wrapper.getQueue(), [])


if __name__ == "__main__":
    unittest.main(verbosity=2)
