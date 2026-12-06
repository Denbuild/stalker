"""Проверка настоящего HTTP-сервера. Аргумент: путь к собранному бинарнику."""
import contextlib
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import time
import urllib.error
import urllib.request


@contextlib.contextmanager
def running(binary, data):
    with subprocess.Popen([binary, "-addr", "127.0.0.1:0", "-data", data,
                           "-unit", "500ms"], stdout=subprocess.PIPE, text=True) as proc:
        try:
            assert proc.stdout is not None
            address = proc.stdout.readline().strip()
            assert address.startswith("127.0.0.1:"), address
            yield "http://" + address + "/api/"
        finally:
            proc.terminate()
            proc.wait(timeout=5)


def request(base, path, method="GET", token="", body=None, status=200):
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(base + path, data=data, method=method,
                                 headers={"Authorization": "Bearer " + token,
                                          "Content-Type": "application/json"})
    try:
        response = urllib.request.urlopen(req, timeout=3)
    except urllib.error.HTTPError as error:
        response = error
    with response:
        result = json.load(response)
        assert response.status == status, (path, response.status, result)
        return result


def main():
    binary = str(Path(sys.argv[1]).resolve())
    with tempfile.TemporaryDirectory() as data:
        with running(binary, data) as base:
            k = request(base, "guests", "POST", status=201)["token"]
            world = request(base, "world", token=k)
            plan = dict(zone="cottages", forecast=world["forecast"], duration="short",
                        goal="resources", behavior="risky", gear=[])
            assert not request(base, "preview", "POST", k, plan)["protected"]
            request(base, "expeditions", "POST", k, plan, 201)
            request(base, "expeditions", "POST", k, plan, 409)
        time.sleep(0.55)
        with running(binary, data) as base:
            p = request(base, "base", token=k)
            assert p["active"] is None and len(p["reports"]) == 1 and p["health"] < 100
            sold = request(base, "base/sell", "POST", k, {"item": "scrap"})
            assert sold["money"] == p["money"] + 3
            request(base, "base/heal", "POST", k)
            time.sleep(0.55)
            assert request(base, "base", token=k)["health"] == 100
            print("HTTP smoke OK: guest, forecast, preview, dispatch, conflict, restart, report, sale, healing")


if __name__ == "__main__":
    main()
