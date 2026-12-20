"""Confined stdio replay of two fixed repository peers on a disposable host."""
import copy
import json
from pathlib import Path
import selectors
import shutil
import subprocess
import sys
from tempfile import TemporaryDirectory
from time import monotonic

from spikes.sf09a.run import ENV, check, command, digest
from spikes.sf09b.host import EXPECTED, GOLDEN, INPUTS, encode, verify
from spikes.sf09b.run import GO, HERE, check_faults, refused, snapshot
from spikes.sf09c.supervisor import BUDGET, Channel, cleanup
from spikes.sf09d import probe
from spikes.sf09d.admission import dispatch, guarantees, pin
from spikes.sf09d.isolation import require_host


def build(tmp):
    stage = tmp / "source"
    stage.mkdir()
    for name in ("go.mod", "main.go"):
        shutil.copyfile(GO / name, stage / name)
    guard = Path(__file__).with_name("guard_darwin.go.txt").read_text()
    (stage / "guard_darwin.go").write_text(
        guard.replace('"PROFILE_PLACEHOLDER"', json.dumps(probe.PROFILE.decode())))
    binary = tmp / "guarded"
    env = dict(ENV, CGO_ENABLED="1")
    check(command("go", "env", "GOOS", "CGO_ENABLED", cwd=stage, env=env) == "darwin\n1",
          "missing Darwin guard")
    check("guard_darwin.go" in command("go", "list", "-f", "{{.CgoFiles}}", ".", cwd=stage, env=env),
          "guard excluded")
    command("go", "build", "-trimpath", "-o", binary, ".", cwd=stage, env=env)
    return binary


def talk(argv, view, scratch, conversation):
    deadline = monotonic() + 30
    with selectors.DefaultSelector() as selector:
        child = subprocess.Popen(argv, stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                                 stderr=subprocess.PIPE, cwd=view, close_fds=True, bufsize=0,
                                 start_new_session=True, env=dict(PATH="", HOME=str(scratch),
                                                                  TMPDIR=str(scratch)))
        try:
            channel = Channel(child, selector)
            replies = bytearray()
            for index, step in enumerate(conversation):
                if "method" in step:
                    end = min(deadline, monotonic() + BUDGET[step["method"]])
                    channel.send(encode(step), end)
                else:
                    replies.extend(channel.line(end))
                    verify(conversation[:index+1], replies)
            channel.finish(end)
            check(channel.stderr_bytes == 0, "unexpected peer diagnostics")
            return verify(conversation, replies)
        finally:
            status = cleanup(child)
            for pipe in (child.stdin, child.stdout, child.stderr):
                pipe.close()
            check(status == "ok", "quarantine surviving process")
            if child.returncode:
                print("peer exit", child.returncode, file=sys.stderr)


def session(root, language, content, interpreter, conversation):
    require_host()
    view, scratch = root / "view", root / "scratch"
    scratch.mkdir(mode=0o700)
    inputs = view / "inputs"
    for ref, payload in INPUTS.items():
        folder = inputs / ref
        folder.mkdir(parents=True)
        (folder / "archive").write_bytes(payload)
        (folder / "expected.sha256").write_bytes((EXPECTED + "\n").encode())
        for file in folder.iterdir():
            file.chmod(0o444)
    before = snapshot(view)
    if language == "python":
        python = Path(sys.executable).resolve()
        check(digest(python) == interpreter, "interpreter changed")
        source = (Path(probe.__file__).read_text() + "\nimport hashlib,json,re,stat,sys\n"
                  "hashlib.sha256(b'')\nbootstrap(sys.argv[1],sys.argv[2])\n" + content.decode())
        argv = [python, "-I", "-S", "-B", "-c", source, inputs, scratch]
    else:
        executable = root / "peer"
        with executable.open("xb") as stream:
            stream.write(content)
        executable.chmod(0o500)
        check(executable.read_bytes() == content, "staging changed")
        argv = [executable, view, inputs, scratch]
    frames = talk(argv, view, scratch, conversation)
    check(snapshot(view) == before, "changed inputs")
    return frames


def run(tmp):
    require_host()
    interpreter = digest(Path(sys.executable).resolve())
    results = {"interpreter": interpreter}
    for language, image in (("python", HERE / "peer.py"), ("go", build(tmp))):
        descriptor = pin(image)

        def replay(conversation):
            with TemporaryDirectory(dir=tmp) as work:
                return dispatch(descriptor, image, guarantees, lambda content:
                                session(Path(work), language, content, interpreter, conversation))

        frames = replay(GOLDEN)
        replies = [f for f in frames if "method" not in f]
        check_faults(replies)
        hello = copy.deepcopy(replies[0])
        hello["result"]["protocol"] = "steadkit/9"
        refused("incompatible", verify, GOLDEN[:2], encode(hello))
        for ref in ("input-99", "input-1"):
            request = copy.deepcopy(GOLDEN[2])
            request["params"]["inputRef"] = ref
            unavailable = dict(jsonrpc="2.0", id=request["id"],
                               error=dict(code=-32001, message="input unavailable"))
            replay([*GOLDEN[:2], request, unavailable, *GOLDEN[-2:]])
        results[language] = dict(sha256=descriptor.digests[0], frames=frames, unavailable=2,
                                 cleanup="ok", replyMutations="rejected")
    return results
