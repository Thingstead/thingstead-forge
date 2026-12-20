"""POSIX supervisor for the fixed SF-09C test dialogue only."""
import os
import selectors
import signal
from subprocess import TimeoutExpired
from time import monotonic, sleep

from spikes.sf09b.host import GOLDEN, LIMIT, Refusal, encode, verify

STDERR_LIMIT = 8192
BUDGET = {"initialize": 2, "invoke": 5, "cancel": 1, "shutdown": 1}


def remaining(deadline):
    seconds = deadline - monotonic()
    if seconds <= 0:
        raise Refusal("timeout")
    return seconds


class Channel:
    """Drive all three pipes with the same absolute deadline per phase."""

    def __init__(self, child, selector):
        self.child = child
        self.selector = selector
        self.buffer = bytearray()
        self.stderr_bytes = 0
        for pipe in (child.stdout, child.stderr, child.stdin):
            os.set_blocking(pipe.fileno(), False)
        for pipe in (child.stderr, child.stdout):
            selector.register(pipe, selectors.EVENT_READ)

    def pump(self, deadline):
        events = self.selector.select(remaining(deadline))
        remaining(deadline)
        writable = False
        for key, _ in events:
            pipe = key.fileobj
            if pipe is self.child.stdin:
                writable = True
                continue
            diagnostic = pipe is self.child.stderr
            room = STDERR_LIMIT - self.stderr_bytes if diagnostic else LIMIT - len(self.buffer)
            try:
                data = os.read(key.fd, room + 1)
            except BlockingIOError:
                continue
            if not data:
                self.selector.unregister(pipe)
                pipe.close()
            elif diagnostic:
                self.stderr_bytes += len(data)
                if self.stderr_bytes > STDERR_LIMIT:
                    raise Refusal("limit")
            else:
                self.buffer.extend(data)
                if len(self.buffer) > LIMIT and b"\n" not in self.buffer:
                    raise Refusal("limit")
        return writable

    def send(self, data, deadline):
        pipe = self.child.stdin
        self.selector.register(pipe, selectors.EVENT_WRITE)
        try:
            while data:
                ready = self.pump(deadline)
                if self.buffer:
                    raise Refusal("protocol")  # reply before dispatch
                if self.child.stdout.closed:
                    raise Refusal("exit")
                if ready:
                    try:
                        data = data[os.write(pipe.fileno(), data):]
                    except BlockingIOError:
                        continue
        finally:
            self.selector.unregister(pipe)

    def line(self, deadline):
        while b"\n" not in self.buffer:
            if self.child.stdout.closed:
                raise Refusal("protocol" if self.buffer else "exit")
            self.pump(deadline)
        end = self.buffer.index(b"\n") + 1
        result = bytes(self.buffer[:end])
        del self.buffer[:end]
        return result

    def finish(self, deadline):
        self.child.stdin.close()
        while self.selector.get_map():
            if self.buffer:
                raise Refusal("protocol")
            self.pump(deadline)
        if self.child.wait(timeout=remaining(deadline)) != 0:
            raise Refusal("exit")
        if group_exists(self.child.pid):
            raise Refusal("cleanup")


def group_exists(pgid):
    try:
        os.killpg(pgid, 0)
    except ProcessLookupError:
        return False
    return True


def cleanup(child):
    """The trusted launcher creates a new session with PGID equal to PID."""
    deadline = monotonic() + 2
    signalled = False
    while monotonic() < deadline:
        try:
            # Reap first on EOF. A leader may already be gone while its
            # descendants still own the output pipes.
            if child.poll() is not None and not group_exists(child.pid):
                return "ok"
            if not signalled:
                os.killpg(child.pid, signal.SIGKILL)
                signalled = True
        except OSError:
            # A signal racing process exit is inconclusive. Keep checking
            # until we prove both conditions or exhaust the same budget.
            pass
        sleep(0.005)
    return "cleanup"


def cancel_timeout(channel, request, end, report):
    """Discard any evidence once timed out, even on a successful cancellation."""
    start = monotonic()
    deadline = min(end, start + BUDGET["cancel"])
    cancel = dict(jsonrpc="2.0", id="cancel-timeout", method="cancel",
                  params={"requestId": request["id"]})
    expected = [dict(GOLDEN[8], id=request["id"]), dict(GOLDEN[9], id=cancel["id"])]
    try:
        channel.send(encode(cancel), deadline)
        report["cancelSent"] = True
        for reply in expected:
            verify([reply], channel.line(deadline))
    except (Refusal, OSError):
        pass  # Keep the invocation timeout as the first failure.
    finally:
        report["cancelGraceMs"] = (monotonic() - start) * 1000


def dialogue(channel, report, end):
    # r4 deliberately stays pending. Its cancellation and both terminal replies
    # share one deadline. The shutdown deadline also includes EOF and exit.
    for index, count in ((0, 1), (2, 1), (4, 1), (6, 0), (7, 2), (10, 1)):
        request = GOLDEN[index]
        phase = report["phase"] = request["method"]
        start = monotonic()
        deadline = min(end, start + BUDGET[phase])
        try:
            channel.send(encode(request), deadline)
            if phase == "cancel":
                report["cancelSent"] = True
            for reply in GOLDEN[index + 1:index + 1 + count]:
                verify([request, reply], channel.line(deadline))
                remaining(deadline)
            if phase == "shutdown":
                channel.finish(deadline)
                remaining(deadline)
        except TimeoutExpired:
            raise Refusal("timeout") from None
        except Refusal as error:
            if str(error) == "timeout" and phase == "invoke":
                cancel_timeout(channel, request, end, report)
            raise
        finally:
            report["phaseMs"] = (monotonic() - start) * 1000 - report["cancelGraceMs"]


def supervise(scenario, work):
    """Run one trusted scenario. Admission failures propagate before launch."""
    from spikes.sf09c.containment import launch

    report = dict(reason="ok", cleanup="ok", frames=0, cancelSent=False,
                  cancelGraceMs=0, phaseMs=0, stderrBytes=0, phase="initialize")
    start = monotonic()
    with selectors.DefaultSelector() as selector:
        child = launch(scenario, work)
        report["pid"] = child.pid
        channel = None
        completed = False
        try:
            channel = Channel(child, selector)
            dialogue(channel, report, start + 30)
            completed = True
            report["frames"] = len(GOLDEN)
        except Refusal as error:
            report["reason"] = str(error)
        except OSError:
            report["reason"] = "exit"
        finally:
            cleaning = monotonic()
            if not completed:
                report["cleanup"] = cleanup(child)
            for pipe in (child.stdin, child.stdout, child.stderr):
                pipe.close()
            if channel:
                report["stderrBytes"] = channel.stderr_bytes
            report["cleanupMs"] = (monotonic() - cleaning) * 1000
            report["elapsedMs"] = (monotonic() - start) * 1000
    return report
