"""Check the image and smoke-test its packed executable without Docker."""

import gzip
import json
import os
from pathlib import Path
import signal
import socket
import sqlite3
import ssl
import subprocess
import sys
import tarfile
import tempfile
import time
import urllib.request


with tempfile.TemporaryDirectory() as temporary:
    root = Path(temporary)
    files = {}
    directories = {}
    with tarfile.open(sys.argv[1]) as archive:
        manifest = json.load(archive.extractfile("manifest.json"))[0]
        config = json.load(archive.extractfile(manifest["Config"]))
        assert config["os"] == "linux"
        assert config["architecture"] == "amd64"
        assert config["config"]["Entrypoint"] == ["/bin/nerugaysyabot"]
        assert config["config"]["WorkingDir"] == "/data"
        image_env = dict(item.split("=", 1) for item in config["config"]["Env"])
        assert image_env["DB_PATH"] == "/data/stats.db"
        assert image_env["METRICS_ADDR"] == ":2112"
        assert image_env["SSL_CERT_FILE"] == "/etc/ssl/certs/ca-certificates.crt"
        assert len(manifest["Layers"]) == 1
        with tarfile.open(fileobj=archive.extractfile(manifest["Layers"][0])) as layer:
            for member in layer:
                path = str(Path(member.name))
                if member.isdir():
                    directories[path] = member.mode
                else:
                    assert member.isfile(), f"Unexpected link/device: {path}"
                    if path == "bin/nerugaysyabot":
                        assert member.mode & 0o111 == 0o111
                    files[path] = layer.extractfile(member).read()

    assert set(files) == {
        "bin/nerugaysyabot",
        "etc/ssl/certs/ca-certificates.crt",
    }, f"Unexpected runtime dependencies: {files.keys()}"
    assert directories["tmp"] == 0o1777
    assert directories["data"] == 0o755
    for path, content in files.items():
        target = root / path
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_bytes(content)
    binary = root / "bin/nerugaysyabot"
    binary.chmod(0o755)
    certs = root / "etc/ssl/certs/ca-certificates.crt"
    roots = ssl.create_default_context(cafile=certs).get_ca_certs(binary_form=True)
    original_roots = ssl.create_default_context(cafile=sys.argv[2]).get_ca_certs(
        binary_form=True
    )
    assert roots and set(roots) == set(original_roots), "CA trust anchors changed"

    # Inspect an unpacked copy; execute the packed original below.
    unpacked = root / "unpacked"
    unpacked.write_bytes(binary.read_bytes())
    subprocess.run(["upx", "-d", str(unpacked)], check=True)
    with unpacked.open("rb") as executable:
        elf_header = executable.read(20)
    assert elf_header[:4] == b"\x7fELF"
    assert int.from_bytes(elf_header[18:20], "little") == 62  # x86-64
    headers = subprocess.check_output(["readelf", "-l", str(unpacked)], text=True)
    dynamic = subprocess.check_output(["readelf", "-d", str(unpacked)], text=True)
    assert "INTERP" not in headers
    assert "NEEDED" not in dynamic

    data = root / "data"
    data.mkdir()
    with socket.socket() as listener:
        listener.bind(("127.0.0.1", 0))
        port = listener.getsockname()[1]
    env = os.environ | image_env
    env.update(
        BOT_TOKEN="0:" + "x" * 35,
        DB_PATH=str(data / "stats.db"),
        METRICS_ADDR=f"127.0.0.1:{port}",
        SSL_CERT_FILE=str(certs),
    )
    log_path = root / "bot.log"
    with log_path.open("w+") as log:
        process = subprocess.Popen([binary], cwd=data, env=env, stdout=log, stderr=log)
        try:
            for _ in range(100):
                if "Handling updates..." in log_path.read_text():
                    break
                time.sleep(0.05)
            else:
                raise AssertionError("Packed bot did not finish startup")
            request = urllib.request.Request(
                f"http://127.0.0.1:{port}/metrics",
                headers={"Accept-Encoding": "gzip"},
            )
            with urllib.request.urlopen(request, timeout=5) as response:
                assert response.headers["Content-Encoding"] == "gzip"
                metrics = gzip.decompress(response.read()).decode()
            for metric in (
                "messages", "profane_messages", "replies", "stats_requests", "db_errors"
            ):
                assert f"nerugaysya_{metric}_total 0" in metrics
            with sqlite3.connect(data / "stats.db") as db:
                assert [row[1] for row in db.execute("PRAGMA table_info(users)")] == [
                    "user_id",
                    "swear_count",
                ]
                db.execute("SELECT chat_id, user_id, name, is_bot FROM chat_users LIMIT 0")
            process.send_signal(signal.SIGTERM)
            assert process.wait(timeout=10) == 0
            assert "Done" in log_path.read_text()
        finally:
            if process.poll() is None:
                process.kill()
                process.wait()
            log.seek(0)
            print(log.read())
    print(f"Image payload: {sum(map(len, files.values())):,} bytes; smoke test passed")
