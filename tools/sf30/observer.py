"""SF-30A grading for the pinned Linux discovery rehearsal only."""
from dataclasses import dataclass
from hashlib import sha256
import re

ROOTS = ("/tmp/demo/api", "/tmp/demo/app")
RUNTIME = {"/sys/kernel/mm/transparent_hugepage/hpage_pmd_size", "/sys/fs/cgroup/cpu.max",
           "/proc/self/cgroup", "/proc/self/mountinfo", "/proc/self/auxv"}
CONTROLS = frozenset({"list", "read", "write", "child", "refused", "denied"})


def digest(raw):
    return sha256(raw).hexdigest()


@dataclass(frozen=True)
class Observation:
    before: frozenset[str]
    after: frozenset[str]
    complete: bool
    unexpected: bool
    stable: bool

    def verdict(self, *, require_publish=False):
        if self.unexpected or not self.stable:
            return "failed"
        if not self.complete or self.before != CONTROLS or self.after != CONTROLS:
            return "blocked"
        # This adapter has no conditional-publish evidence.
        return "blocked" if require_publish else "ready"


def calls(trace):
    """Rejoin interleaved strace calls per thread, preserving trace gaps."""
    pending = {}
    for line in trace.splitlines():
        fields = line.split(None, 1)
        if len(fields) != 2 or not fields[0].isdigit():
            yield "", "gap"
            continue
        pid, call = fields
        if pid in pending and not call.startswith("<... "):
            yield pid, "gap"
        if call.startswith("<... "):
            resumed = re.fullmatch(r"<\.\.\. (\w+) resumed>(.*)", call)
            start = pending.pop(pid, "")
            if not resumed or not start.startswith(resumed[1] + "("):
                yield pid, "gap"
                continue
            call = start + resumed[2]
        if call.endswith("<unfinished ...>"):
            if pid in pending:
                yield pid, "gap"
            pending[pid] = call.removesuffix("<unfinished ...>").rstrip()
        else:
            yield pid, call
    if pending or not trace.endswith("\n"):
        yield "", "gap"


def controls(trace):
    patterns = {
        "list": r"getdents64\(\d+</tmp/control>.* = [1-9]",
        "read": r"read\(\d+</tmp/control/sample>.* = [1-9]",
        "write": r"write\(\d+</tmp/control/out>.* = [1-9]",
        "child": r'execve\("/bin/ls",.* = 0$',
        "denied": r'openat\(.*"control/denied", O_RDONLY.* = -1 EACCES ',
        "refused": r'connect\(.*htons\(1\).*"127\.0\.0\.1".* = -1 ECONNREFUSED ',
    }
    seen = set()
    children, executed, succeeded, listed = set(), set(), set(), set()
    clients, refused, denied, failed = set(), set(), set(), set()
    parent = None
    started, ended = set(), set()
    for pid, call in calls(trace):
        if call == "gap" or pid in ended:
            return frozenset()
        started.add(pid)
        if parent is None:
            parent = pid
            if not call.startswith('execve("/bin/sh",') or not call.endswith(" = 0"):
                return frozenset()
        if pid == parent and call.startswith("clone(") and "CLONE_THREAD" not in call:
            child = re.search(r" = ([1-9]\d*)$", call)
            if child and child[1] != parent:
                children.add(child[1])
        if call.startswith('execve("/usr/bin/nc",') and call.endswith(" = 0"):
            clients.add(pid)
        if call == "+++ exited with 1 +++":
            failed.add(pid)
        if call == "+++ exited with 0 +++":
            succeeded.add(pid)
        if call == "+++ exited with 0 +++" or call == "+++ exited with 1 +++":
            ended.add(pid)
        for code, pattern in patterns.items():
            if re.match(pattern, call):
                if code == "child":
                    executed.add(pid)
                elif code == "list" and pid in executed:
                    listed.add(pid)
                elif code in {"read", "write"} and pid == parent:
                    seen.add(code)
                elif code == "refused" and pid in clients:
                    refused.add(pid)
                elif code == "denied":
                    denied.add(pid)
    if children & denied & (failed - clients):
        seen.add("denied")
    if children & refused & failed:
        seen.add("refused")
    if parent in succeeded and children & executed & listed & succeeded:
        seen.update({"child", "list"})
    if started != children | {parent}:
        return frozenset()
    return frozenset(seen if started == ended else ())


def selected(path):
    return any(path == root or path.startswith(root + "/") for root in ROOTS)


def trace_events(trace, cwd="/tmp/demo"):
    """Reduce private Linux events to coverage and policy bits."""
    started, ended, expected = set(), set(), set()
    reads, lists = set(), set()
    signalled = set()
    descriptors = {"0": "/dev/null<char 1:3>", "1": "/tmp/out", "2": "/tmp/err"}
    polls, counters = set(), set()
    observed_cwd = False
    gap = unexpected = exited = output = False
    leader = None
    for pid, call in calls(trace):
        if call == "gap":
            gap = True
            continue
        if pid in ended or exited:
            gap |= not call.startswith("+++ exited") or pid in ended
            # Still inspect the record. A violation outranks a gap.
        started.add(pid)
        op = call.partition("(")[0]
        if leader is None:
            leader = pid
            expected.add(pid)
            invocation = ('execve("/tmp/forge", ["/tmp/forge", "discover", "--repo", '
                          '"demo/app=/tmp/demo/app", "--repo", "demo/api=/tmp/demo/api", '
                          '"--format", "json"], ')
            if call.startswith(invocation) and call.endswith("/* 0 vars */) = 0"):
                continue
            gap = True
        if op in {"read", "pread64", "getdents64", "fstat", "fcntl", "close", "write"}:
            fd = re.match(r"\w+\((\d+)<(.+?)>(?:,|\))", call)
            if not fd or " = -1 " in call:
                unexpected = True
                continue
            number, target = fd.groups()
            if target.startswith("{eventfd-count=") and number in counters and op == "write":
                unexpected |= not call.endswith(" = 8")
                continue
            if descriptors.get(number) != target:
                gap = True
                if op == "write" or not (selected(target) or target in RUNTIME or
                        re.fullmatch(rf"/proc/{leader}/(auxv|mountinfo|cgroup)", target)):
                    unexpected = True
                continue
        if call == "+++ exited with 0 +++":
            ended.add(pid)
        elif op == "exit_group" and call.startswith("exit_group(0)"):
            exited = True
        elif op in {"exit_group", "exit"} or call.startswith("+++ exited with "):
            gap = True
        elif op == "clone" and "CLONE_THREAD" in call:
            child = re.search(r" = (\d+)$", call)
            if child:
                expected.add(child[1])
            else:
                gap = True
        elif op in {"openat", "newfstatat"}:
            match = re.match(r'\w+\((?:AT_FDCWD|\d+)<([^>]+)>, "([^"\\]+)", (.*)', call)
            if not match:
                unexpected = True
                continue
            base, name, flags = match.groups()
            directory = call.split("(", 1)[1].split("<", 1)[0]
            if directory == "AT_FDCWD":
                observed_cwd = True
                gap |= base != cwd
            elif descriptors.get(directory) != base:
                gap = True
            path = name if name.startswith("/") else base if name == "." else base + "/" + name
            if ".." in path.split("/") or " = -1 " in flags:
                unexpected = True
            elif op == "openat":
                modes = set(flags.partition(")")[0].split("|"))
                if not (selected(path) or path in RUNTIME) or "O_RDONLY" not in modes or modes - {
                    "O_RDONLY", "O_CLOEXEC", "O_NOFOLLOW", "O_NOCTTY", "O_NONBLOCK"
                }:
                    unexpected = True
                result = re.search(r" = (\d+)<([^>]+)>$", flags)
                resolved = path.replace("/proc/self/", f"/proc/{leader}/")
                if not result:
                    gap = True
                elif result[2] != resolved:
                    unexpected = True
                else:
                    gap |= result[1] in descriptors
                    descriptors[result[1]] = resolved
            elif not selected(path) and path not in {"/", "/tmp", "/tmp/demo"}:
                unexpected = True
        elif op in {"read", "pread64", "getdents64"}:
            match = re.match(r"\w+\(\d+<([^>]+)>,.* = (\d+)$", call)
            if not match:
                unexpected = True
                continue
            path, count = match.groups()
            if selected(path):
                if int(count):
                    (lists if op == "getdents64" else reads).add(path)
            elif op == "getdents64" or not (
                path in RUNTIME or re.fullmatch(rf"/proc/{leader}/(auxv|mountinfo|cgroup)", path)
            ):
                unexpected = True
        elif op == "write" and call.startswith("write(1</tmp/out>,"):
            output |= bool(re.search(r" = [1-9]\d*$", call))
        elif op == "mmap" and "MAP_ANONYMOUS" in call and ", -1, 0)" in call:
            continue
        elif op in {"close", "fstat"}:
            unexpected |= not call.endswith(" = 0")
            if op == "close":
                del descriptors[number]
        elif op in {"epoll_create1", "eventfd2"}:
            created = re.search(r" = (\d+)<(anon_inode:\[eventpoll\]|\{eventfd-count=.*\})>$", call)
            if not created or (op == "eventfd2") != created[2].startswith("{"):
                unexpected = True
            else:
                (polls if op == "epoll_create1" else counters).add(created[1])
        elif op in {"epoll_ctl", "epoll_pwait"}:
            poll = re.match(r"\w+\((\d+)<anon_inode:\[eventpoll\]>", call)
            if not poll or poll[1] not in polls:
                gap = True
            if op == "epoll_ctl":
                watched = re.search(r"EPOLL_CTL_ADD, (\d+)<([^>]+)>", call)
                if not watched:
                    unexpected = True
                elif watched[2].startswith("{eventfd-count="):
                    unexpected |= watched[1] not in counters or not call.endswith(" = 0")
                else:
                    # Go probes regular files for pollability. Linux refuses this.
                    gap |= descriptors.get(watched[1]) != watched[2]
                    unexpected |= not call.endswith(" = -1 EPERM (Operation not permitted)")
                    unexpected |= not (selected(watched[2]) or watched[2] == f"/proc/{leader}/auxv")
            elif " = -1 " in call and " = -1 EINTR " not in call:
                unexpected = True
        elif op == "fcntl" and re.search(r", F_(GETFD|GETFL|SETFL)\b", call):
            continue
        elif op == "tgkill":
            # Go uses SIGURG for async preemption of its own threads.
            signal = re.fullmatch(rf"tgkill\({leader}, (\d+), SIGURG\)\s+= 0", call)
            if signal:
                signalled.add(signal[1])
            else:
                unexpected = True
        elif call.startswith("--- SIGURG "):
            continue
        else:
            # Includes denied attempts, non-thread children and unknown syscalls.
            unexpected = True
    unexpected |= not signalled <= expected
    complete = (not gap and observed_cwd and started == ended == expected and exited and output
                and set(ROOTS) <= lists and {ROOTS[0]+"/Api.csproj", ROOTS[1]+"/web/package.json"} <= reads)
    return complete, unexpected
