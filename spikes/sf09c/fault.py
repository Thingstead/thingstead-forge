"""Fixed transcript responder used only inside the SF-09C test sandbox."""
import os
import signal
import sys
import time


def exercise(case, frames):
    signal.alarm(35)  # Backstop if the test host itself dies.
    output = sys.stdout.buffer

    def request(i):
        if sys.stdin.buffer.readline(65538) != frames[i]:
            sys.exit(75)

    def send(data):
        output.write(data)
        output.flush()

    request(0)
    bad = {
        "duplicate": b'{"id":"r1",' + frames[1][1:],
        "batch": b"[]\n",
        "method": b'{"jsonrpc":"2.0","id":"r1","method":"other","params":{}}\n',
        "utf8": b"\xff\n",
        "truncated": frames[1][:-1],
        "empty": b"",
    }
    if case in bad:
        send(bad[case])
        return
    if case == "init-hang":
        time.sleep(20)
        return
    if case.startswith("stderr-"):
        sys.stderr.buffer.write(b"Z" * (8192 + int(case == "stderr-over")))
        sys.stderr.buffer.flush()
    hello = frames[1]
    if case.startswith("frame-"):
        hello = hello[:-1].ljust(65536 + int(case == "frame-over")) + b"\n"
    send(hello)
    request(2)
    if case == "crash":
        os._exit(81)
    if case == "invoke-hang":
        cancel = sys.stdin.buffer.readline(65538)
        if cancel == b'{"jsonrpc":"2.0","id":"cancel-timeout","method":"cancel","params":{"requestId":"r2"}}\n':
            with open("cancel.received", "xb") as f:
                f.write(b"r2\n")
        time.sleep(20)
        return
    send(frames[3])
    request(4)
    send(frames[5])
    request(6)
    request(7)
    if case == "late":
        send(frames[3].replace(b'"r2"', b'"r4"').replace(b'"a2"', b'"a4"'))
        time.sleep(20)
        return
    send(frames[8] + frames[9])
    request(10)
    if case == "grandchild":
        if os.fork() == 0:
            signal.alarm(20)
            with open("grandchild.pid", "x") as f:
                print(os.getpid(), file=f)
            time.sleep(15)  # Hold the inherited stdout well past shutdown.
            os._exit(0)
        time.sleep(15)
        return
    send(frames[11])
