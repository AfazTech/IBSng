"""Bounded local-only Netrix HTTP/logging smoke load; not AAA benchmark."""
import argparse
import concurrent.futures
import http.client
import json
import math
import os
import pathlib
import platform
import signal
import socket
import subprocess
import tempfile
import time

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("binary", type=pathlib.Path)
parser.add_argument("--rounds", type=int, default=1, help="4,000 requests per round on one process")
args = parser.parse_args()
if not 1 <= args.rounds <= 1000:
    parser.error("--rounds must be between 1 and 1000")
binary = args.binary.resolve(strict=True)
workers, per_worker = 16, 250

def percentile(values, p):
    return round(sorted(values)[math.ceil(len(values)*p/100)-1], 3)

with tempfile.TemporaryDirectory(prefix="netrix-load-") as tmp:
    root = pathlib.Path(tmp)
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        port = sock.getsockname()[1]
    config = root / "config.json"
    logs = root / "logs"
    config.write_text(json.dumps({"listen": f"127.0.0.1:{port}", "logging": {"directory": str(logs), "max_bytes": 1048576, "backups": 2, "queue": 64, "compress": True}}), encoding="utf-8")
    def request(path):
        c = http.client.HTTPConnection("127.0.0.1", port, timeout=3)
        try:
            c.request("GET", path)
            r = c.getresponse()
            return r.status, json.loads(r.read())
        finally:
            c.close()
    def batch():
        c = http.client.HTTPConnection("127.0.0.1", port, timeout=3)
        samples, failures = [], 0
        try:
            for _ in range(per_worker):
                start = time.perf_counter()
                try:
                    c.request("GET", "/health/live")
                    r = c.getresponse()
                    if r.status != 200 or json.loads(r.read()) != {"status":"alive"}:
                        failures += 1
                    else:
                        samples.append((time.perf_counter()-start)*1000)
                except (OSError, http.client.HTTPException, ValueError):
                    failures += 1
                    c.close()
        finally:
            c.close()
        return samples, failures
    with (root/"stderr.log").open("wb") as err:
        started = time.perf_counter()
        proc = subprocess.Popen([str(binary),"serve","--config",str(config)],cwd=root,env=dict(os.environ,PATH=""),stdout=subprocess.DEVNULL,stderr=err)
        try:
            until = time.monotonic()+10
            while True:
                if proc.poll() is not None:
                    raise RuntimeError("startup failed")
                try:
                    status, payload = request("/health/live")
                    if status==200 and payload=={"status":"alive"}:
                        break
                except OSError:
                    if time.monotonic()>until:
                        raise
                if time.monotonic()>until:
                    raise RuntimeError("startup timeout")
                time.sleep(.02)
            startup_ms=round((time.perf_counter()-started)*1000,3)
            for _ in range(32):
                assert request("/health/live")[0]==200
            start=time.perf_counter()
            samples, failures = [], 0
            with concurrent.futures.ThreadPoolExecutor(max_workers=workers) as pool:
                for _ in range(args.rounds):
                    for result, errors in pool.map(lambda _: batch(), range(workers)):
                        samples.extend(result)
                        failures += errors
            elapsed=time.perf_counter()-start
            status, health=request("/health/logging")
            _, background=request("/health/background")
            rss=None
            proc_status=pathlib.Path(f"/proc/{proc.pid}/status")
            if proc_status.exists():
                for line in proc_status.read_text().splitlines():
                    if line.startswith("VmHWM:"):
                        rss=int(line.split()[1])
            before=time.perf_counter()
            proc.send_signal(signal.SIGTERM)
            rc=proc.wait(timeout=10)
            summary={"os":platform.platform(),"workers":workers,"rounds":args.rounds,"requests":args.rounds*workers*per_worker,"success":len(samples),"failures":failures,"seconds":round(elapsed,3),"requests_per_second":round(len(samples)/elapsed,1),"p50_ms":percentile(samples,50) if samples else None,"p95_ms":percentile(samples,95) if samples else None,"p99_ms":percentile(samples,99) if samples else None,"startup_ms":startup_ms,"peak_rss_kib":rss,"logging_health_http":status,"logging_health":health,"background":background,"shutdown_ms":round((time.perf_counter()-before)*1000,3),"exit_code":rc}
            print(json.dumps(summary,sort_keys=True))
            if failures or rc:
                raise RuntimeError("load smoke failed")
        finally:
            if proc.poll() is None:
                proc.kill()
                proc.wait(timeout=5)
