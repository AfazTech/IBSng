"""Run a real standalone Netrix executable, with no toolchains on its PATH."""
import json
import os
import pathlib
import re
import signal
import socket
import subprocess
import sys
import tempfile
import time
import urllib.request

binary = pathlib.Path(sys.argv[1]).resolve(strict=True)
with tempfile.TemporaryDirectory(prefix="netrix-smoke-") as tmp:
    root = pathlib.Path(tmp)
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        port = sock.getsockname()[1]
    config = root / "config.json"
    logs = root / "logs"
    config.write_text(json.dumps({"listen": f"127.0.0.1:{port}", "logging": {"directory": str(logs)}}), encoding="utf-8")
    env = dict(os.environ, PATH="")
    base = f"http://127.0.0.1:{port}"
    opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))
    def get(path):
        with opener.open(base + path, timeout=1) as response:
            if response.status != 200:
                raise RuntimeError(f"status {response.status}")
            return response.read()
    with (root / "stderr.log").open("wb") as stderr:
        proc = subprocess.Popen([str(binary), "serve", "--config", str(config)], cwd=root, env=env, stdout=subprocess.DEVNULL, stderr=stderr)
        try:
            deadline = time.monotonic() + 10
            while True:
                if proc.poll() is not None:
                    raise RuntimeError(f"process exited {proc.returncode}")
                try:
                    if json.loads(get("/health/live")) != {"status": "alive"}:
                        raise RuntimeError("incorrect liveness")
                    break
                except OSError:
                    if time.monotonic() >= deadline:
                        raise
                    time.sleep(0.1)
            health = json.loads(get("/health/logging"))
            if health != {"status": "ok", "dropped": 0}:
                raise RuntimeError(f"unexpected logging health {health}")
            process = json.loads(get("/health/process"))
            if not isinstance(process["uptime_ms"], int) or process["uptime_ms"] < 0:
                raise RuntimeError("invalid process uptime")
            if not (0 < process["heap_bytes"] <= process["runtime_bytes"] and process["goroutines"] > 0):
                raise RuntimeError("invalid runtime memory or goroutine metrics")
            if sys.platform.startswith("linux"):
                if not isinstance(process["rss_bytes"], int) or process["rss_bytes"] <= 0 or process["load_1m"] is None:
                    raise RuntimeError("Linux proc metrics missing")
            elif process["rss_bytes"] is not None or process["load_1m"] is not None:
                raise RuntimeError("fabricated unavailable host metric")
            lifecycle = json.loads(get("/health/foundation"))
            if lifecycle["state"] != "ready" or lifecycle["in_flight"] < 0:
                raise RuntimeError("invalid local lifecycle readiness")
            background = json.loads(get("/health/background"))
            if not background["active"] or set(background["classes"]) != {"main", "server", "event", "radius"}:
                raise RuntimeError("invalid local worker diagnostics")
            html = get("/").decode("utf-8")
            assets = re.findall(r'(?:src|href)="(/assets/[^"]+)"', html)
            if "Netrix" not in html or len(assets) < 2:
                raise RuntimeError("missing embedded JS/CSS")
            for asset in assets:
                if not get(asset):
                    raise RuntimeError(f"empty asset {asset}")
            if os.name != "nt":
                proc.send_signal(signal.SIGTERM)
                if proc.wait(timeout=10) != 0:
                    raise RuntimeError("shutdown failed")
            else:
                # Windows native cancellation is covered by Go lifecycle tests;
                # hosted process smoke verifies boot/HTTP/assets, not console signals.
                proc.terminate()
                proc.wait(timeout=10)
        finally:
            if proc.poll() is None:
                proc.kill()
                proc.wait(timeout=5)
    app = [json.loads(line) for line in (logs / "app.log").read_text(encoding="utf-8").splitlines()]
    access = [json.loads(line) for line in (logs / "api-access.log").read_text(encoding="utf-8").splitlines()]
    if not any(row["event"] == "http.started" for row in app):
        raise RuntimeError("missing startup event")
    if os.name != "nt" and not any(row["event"] == "http.stopped" for row in app):
        raise RuntimeError("missing shutdown event")
    if not any(row["event"] == "http.request" and row["status"] == 200 and row.get("request_id") for row in access):
        raise RuntimeError("missing access log")
print("Standalone process, embedded UI, health and log smoke PASS")
