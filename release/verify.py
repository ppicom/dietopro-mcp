import hashlib
import json
import os
import platform
import subprocess
import tarfile
import tempfile
from pathlib import Path

TARGETS = [(system, arch) for system in ("darwin", "linux") for arch in ("amd64", "arm64")]
TOOLS = {"find_food", "get_day", "get_dish", "get_nutrition", "get_shopping_list",
         "get_week_overview"}


def require(ok, message):
    if not ok:
        raise ValueError(message)


def paths(version):
    return [f"dietopro-mcp_{version}_{system}_{arch}.tar.gz" for system, arch in TARGETS]


def smoke(binary, version):
    env = dict(os.environ, DIETOPRO_TOKENS=str(binary.parent / "empty.json"))
    cli = subprocess.check_output([binary, "version"], env=env, text=True)
    require(cli.strip() == f"dietopro-mcp {version}", "wrong CLI version")
    requests = [
        {"id": 1, "method": "initialize", "params": {
            "protocolVersion": "2025-06-18", "capabilities": {},
            "clientInfo": {"name": "release-check", "version": "1"}}},
        {"method": "notifications/initialized"},
        {"id": 2, "method": "tools/list", "params": {}},
    ]
    with subprocess.Popen([binary], stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                          text=True, env=env) as server:
        try:
            for request in requests:
                print(json.dumps(dict(request, jsonrpc="2.0")), file=server.stdin, flush=True)
                if "id" not in request:
                    continue
                reply = json.loads(server.stdout.readline())
                result = reply["result"]
                if request["id"] == 1:
                    require(result["serverInfo"]["version"] == version, "wrong MCP version")
                else:
                    require({tool["name"] for tool in result["tools"]} == TOOLS,
                            "unexpected MCP tools")
        finally:
            server.stdin.close()
            server.wait(timeout=10)


def verify(directory, version):
    archives = paths(version)
    sums = {}
    for line in (directory / "SHA256SUMS").read_text().splitlines():
        digest, name = line.split()
        require(name not in sums, "duplicate checksum")
        sums[name] = digest
    require(set(sums) == set(archives), "unexpected checksum manifest")
    native = (platform.system().lower(), {"x86_64": "amd64", "aarch64": "arm64"}.get(
        platform.machine(), platform.machine()))
    for target, name in zip(TARGETS, archives):
        path = directory / name
        require(hashlib.sha256(path.read_bytes()).hexdigest() == sums[name], "bad checksum")
        with tarfile.open(path) as tar, tempfile.TemporaryDirectory() as tmp:
            require(sorted(tar.getnames()) == ["README.md", "dietopro-mcp"]
                    and all(m.isfile() for m in tar), "unexpected archive contents")
            binary = Path(tmp) / "dietopro-mcp"
            require(tar.getmember(binary.name).mode & 0o111, "binary is not executable")
            binary.write_bytes(tar.extractfile(binary.name).read())
            binary.chmod(0o700)
            metadata = subprocess.check_output(["go", "version", "-m", binary], text=True)
            require(all(k in metadata for k in ("GOOS=" + target[0], "GOARCH=" + target[1],
                                                "CGO_ENABLED=0", "cmd/dietopro-mcp")),
                    "incorrect target metadata")
            require(version.encode() + b"\0" in binary.read_bytes(), "missing version")
            if target == native:
                smoke(binary, version)
            print("Verified", name, "including stdio" if target == native else "via Go metadata")
