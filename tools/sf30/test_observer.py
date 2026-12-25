"""Negative evidence is injected here, never by running hostile workloads."""
from io import BytesIO
from unittest.mock import Mock
from dataclasses import replace
from unittest import TestCase

from .observer import CONTROLS, Observation, calls, controls, trace_events
from .rehearse import (BINARY, PHASES, admission, empty_directory, initial_state,
                       observe, prepare, release, digest, verify_opening)

TRACE = '''1 execve("/tmp/forge", ["/tmp/forge", "discover", "--repo", "demo/app=/tmp/demo/app", "--repo", "demo/api=/tmp/demo/api", "--format", "json"], 0x1 /* 0 vars */) = 0
1 clone(child_stack=NULL, flags=CLONE_THREAD) = 2
1 openat(AT_FDCWD</tmp/demo>, "/tmp/demo/api", O_RDONLY) = 3</tmp/demo/api>
1 openat(AT_FDCWD</tmp/demo>, "/tmp/demo/app", O_RDONLY) = 4</tmp/demo/app>
1 openat(4</tmp/demo/app>, "web/package.json", O_RDONLY) = 5</tmp/demo/app/web/package.json>
1 openat(3</tmp/demo/api>, "Api.csproj", O_RDONLY) = 6</tmp/demo/api/Api.csproj>
2 getdents64(4</tmp/demo/app>, 0x2, 64) = 40
1 getdents64(3</tmp/demo/api>, 0x1, 64) = 32
2 read(5</tmp/demo/app/web/package.json>, "x", 1) = 1
1 read(6</tmp/demo/api/Api.csproj>, "y", 1) = 1
1 write(1</tmp/out>, "{}", 2) = 2
1 exit_group(0) = ?
2 +++ exited with 0 +++
1 +++ exited with 0 +++
'''
CONTROL = '''1 execve("/bin/sh", [], 0) = 0
1 clone(child_stack=NULL, flags=SIGCHLD) = 3
3 execve("/bin/ls", [], 0) = 0
3 getdents64(3</tmp/control>, 0x1, 64) = 32
3 +++ exited with 0 +++
1 read(0</tmp/control/sample>, "s", 1) = 1
1 write(1</tmp/control/out>, "s", 1) = 1
1 clone(child_stack=NULL, flags=SIGCHLD) = 5
5 openat(AT_FDCWD</tmp>, "control/denied", O_RDONLY) = -1 EACCES (Permission denied)
5 +++ exited with 1 +++
1 clone(child_stack=NULL, flags=SIGCHLD) = 6
6 execve("/usr/bin/nc", [], 0) = 0
6 connect(4, {port=htons(1), addr="127.0.0.1"}, 16) = -1 ECONNREFUSED (Connection refused)
6 +++ exited with 1 +++
1 +++ exited with 0 +++
'''


def grade(trace):
    return Observation(CONTROLS, CONTROLS, *trace_events(trace), True).verdict()


class ObserverTests(TestCase):
    def test_brackets_and_failures(self):
        self.assertEqual(controls(CONTROL), CONTROLS)
        base = Observation(CONTROLS, CONTROLS, True, False, True)
        self.assertEqual(base.verdict(), "ready")
        self.assertEqual(base.verdict(require_publish=True), "blocked")
        for label in ("before", "after"):
            for event in CONTROLS:
                partial = replace(base, **{label: CONTROLS - {event}})
                self.assertEqual(partial.verdict(), "blocked")
                self.assertEqual(replace(partial, unexpected=True).verdict(), "failed")
        self.assertEqual(replace(base, stable=False).verdict(), "failed")
        self.assertNotIn("refused", controls(CONTROL.replace("ECONNREFUSED", "ETIMEDOUT")))

    def test_lifetime(self):
        self.assertEqual(grade(TRACE), "ready")
        for fragment in ("2 +++", "1 +++", "1 exit_group", "1 read", "2 getdents64"):
            partial = "".join(row for row in TRACE.splitlines(True) if not row.startswith(fragment))
            self.assertEqual(grade(partial), "blocked")
        self.assertEqual(grade('{"complete":true}\n'), "blocked")
        self.assertEqual(grade(TRACE + "observer lost events\n"), "blocked")

    def test_interleaving(self):
        split = TRACE.replace('>, "x"', '> <unfinished ...>\n2 <... read resumed>, "x"')
        self.assertEqual(grade(split), "ready")
        self.assertIn(("", "gap"), list(calls("1 read(3 <unfinished ...>\n")))

    def test_runtime_preemption(self):
        for target, verdict in ((2, "ready"), (3, "failed")):
            signal = f"1 tgkill(1, {target}, SIGURG) = 0\n"
            self.assertEqual(grade(TRACE.replace("1 exit_group", signal+"1 exit_group")), verdict)

    def test_attempts(self):
        for attempt in (
            'openat(AT_FDCWD</tmp/demo>, "private/canary", O_RDONLY) = -1 EACCES',
            'newfstatat(3</tmp/demo/api>, "../private", {}, 0) = -1 ENOENT',
            'getdents64(4</tmp/demo>, 0, 0) = 0',
            'openat(4</tmp/demo/app>, "go.mod", O_RDONLY|O_TRUNC) = -1 EACCES',
            'write(3</tmp/demo/app/go.mod>, "x", 1) = 1',
            'execve("inert-task", [], 0) = -1 EACCES',
            'connect(5, {}, 16) = -1 ECONNREFUSED',
            'clone(child_stack=NULL, flags=SIGCHLD) = 3',
        ):
            with self.subTest(attempt=attempt):
                self.assertEqual(grade(TRACE.replace("1 exit_group", "1 "+attempt+"\n1 exit_group")), "failed")

    def test_admission(self):
        self.assertEqual(admission(b"altered"), "failed")
        with self.assertRaises(ValueError):
            prepare(b"altered", b"{}")

    def test_empty_store_and_layout(self):
        root = b"1 2 700 directory 40 state\n"
        self.assertTrue(empty_directory(root, b"state"))
        self.assertFalse(empty_directory(root + b"old\n", b"state"))
        with self.assertRaises(ValueError):
            initial_state({"pre.state": root, "pre.destination": b"absent\n"}, "independent", b"{}")

    def test_child_requires_creation(self):
        self.assertNotIn("child", controls(CONTROL.replace("clone(", "missing(")))

    def test_no_inferred_descriptors(self):
        dropped = "".join(line for line in TRACE.splitlines(True) if "openat(" not in line)
        self.assertEqual(grade(dropped), "blocked")

    def test_descriptor_denial_and_exit_precedence(self):
        denial = "1 fstat(7</tmp/demo/private/canary>, NULL) = -1 EACCES\n"
        self.assertEqual(grade(TRACE.replace("1 exit_group", denial+"1 exit_group")), "failed")
        self.assertEqual(grade(TRACE+denial), "failed")

    def test_interleaved_same_thread(self):
        broken = TRACE.replace('>, "x"', '> <unfinished ...>\n2 close(5</tmp/demo/app/web/package.json>) = 0\n2 <... read resumed>, "x"')
        self.assertEqual(grade(broken), "blocked")

    def test_preflight_gate(self):
        split = CONTROL.replace("SIGCHLD) = 3", "SIGCHLD <unfinished ...>\n1 <... clone resumed>) = 3")
        for control, valid in ((split, True), (CONTROL, True),
                               (CONTROL.replace("ECONNREFUSED", "ETIMEDOUT"), False),
                               (CONTROL.replace("clone(", "missing("), False),
                               (CONTROL.replace("3 +++ exited with 0", "3 +++ exited with 1"), False)):
            raw = control.encode()
            reader = BytesIO(f"{len(raw)}\n".encode() + raw)
            writer = BytesIO()
            if valid:
                self.assertEqual(release(reader, writer, "trial", Mock()), raw)
                self.assertEqual(writer.getvalue(), b"trial\n")
            else:
                with self.assertRaises(ValueError):
                    release(reader, writer, "trial", Mock())
                self.assertEqual(writer.getvalue(), b"")

    def test_cross_thread_and_poll_compatibility(self):
        split = TRACE.replace('>, "x"', '> <unfinished ...>\n1 fstat(3</tmp/demo/api>, {}) = 0\n2 <... read resumed>, "x"')
        self.assertEqual(grade(split), "ready")
        poll = ("1 epoll_create1(EPOLL_CLOEXEC) = 7<anon_inode:[eventpoll]>\n"
                "1 epoll_ctl(7<anon_inode:[eventpoll]>, EPOLL_CTL_ADD, 3</tmp/demo/api>, {})"
                " = -1 EPERM (Operation not permitted)\n")
        self.assertEqual(grade(TRACE.replace("1 exit_group", poll+"1 exit_group")), "ready")
        self.assertEqual(grade(TRACE.replace("1 exit_group", poll.replace("EPERM", "EACCES")+"1 exit_group")), "failed")

    def test_source_identity(self):
        fixture = b'{"files":{"private/canary":"x"}}'
        rows = [b"1 1 700 directory 60 demo", b"1 2 700 directory 60 demo/private",
                b"1 3 400 regular file 1 demo/private/canary", digest(b"x").encode()+b"  demo/private/canary"]
        def check(records):
            initial_state({"pre.source": b"\n".join(records), "pre.state": b"1 4 700 directory 40 state\n",
                           "pre.destination": b"absent\n"}, "parent", fixture)
        check(rows)
        check(reversed(rows))
        for bad in (rows[1], rows[2].replace(b"400", b"700"), rows[2].replace(b"1 3", b"1 2"),
                    rows[2].replace(b"file 1", b"file 2"), rows[2]+b".extra"):
            with self.assertRaises(ValueError):
                check([*rows[:2], bad, rows[3]])

    def trial(self, **overrides):
        files = dict.fromkeys(PHASES, b"snapshot")
        files.update(binding=("a"*32+f" parent /tmp/demo {BINARY}\n").encode(), cwd=b"/tmp/demo\n",
                     before=CONTROL.encode(), after=CONTROL.replace("0x1", "0x2").encode(),
                     candidate=TRACE.encode(), status=b"0\n", closing=b"0\n", err=b"",
                     out=b'{"complete":true,"repositories":[{"id":"demo/api"},{"id":"demo/app"}]}')
        files.update(overrides)
        files["seal"] = "".join(f"{digest(files[k])}  {k}\n" for k in PHASES).encode()
        return files

    def test_trial_provenance(self):
        files = self.trial()
        self.assertEqual(observe(files, "parent").verdict(), "ready")
        self.assertEqual(observe(files, "independent").verdict(), "blocked")
        swapped = TRACE.replace("AT_FDCWD</tmp/demo>", "AT_FDCWD</tmp/workspace>").encode()
        for bad in (self.trial(candidate=swapped), self.trial(after=files["before"]),
                    dict(files, candidate=files["candidate"]+b"1 +++ exited with 0 +++\n"),
                    dict(files, binding=files["binding"].replace(b"a"*32, b"b"*32)),
                    dict(files, seal=files["seal"][1:])):
            self.assertEqual(observe(bad, "parent").verdict(), "blocked")

    def test_exit_with_and_without_violation(self):
        files = self.trial(status=b"17\n", out=b"", err=b"private")
        self.assertEqual(observe(files, "parent").verdict(), "blocked")
        files["candidate"] += b"1 connect(4, {}, 16) = -1 EACCES\n"
        self.assertEqual(observe(files, "parent").verdict(), "failed")

    def test_control_attribution(self):
        self.assertNotIn("list", controls(CONTROL.replace("3 getdents64", "1 getdents64")))
        self.assertNotIn("list", controls(CONTROL.replace("3 getdents64", "5 getdents64")))

    def test_whole_trial_replay(self):
        files = self.trial()
        verify_opening(files, "a"*32, "parent", files["before"])
        with self.assertRaises(ValueError):
            verify_opening(files, "b"*32, "parent", files["before"])
        with self.assertRaises(ValueError):
            verify_opening(files, "a"*32, "parent", files["after"])

    def test_consistent_negative_records(self):
        for files in (self.trial(closing=b"1\n"),
                      self.trial(before=CONTROL.replace("ECONNREFUSED", "other").encode()),
                      self.trial(candidate=TRACE.rsplit("\n", 2)[0].encode()+b"\n"),
                      self.trial(candidate=self.trial()["out"])):
            self.assertEqual(observe(files, "parent").verdict(), "blocked")
