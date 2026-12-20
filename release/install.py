import hashlib
import platform
import shutil
import subprocess
import sys
import tarfile
import tempfile
from pathlib import Path

TOOLS = Path(".tools/release")
CLIFF = "2.14.2"
RELEASER = "2.20.6"
DIGESTS = {
    "Darwin_arm64": (
        "aarch64-apple-darwin",
        "a0be97e237d440d34c5e508ec21d070b2c85cbb8be48a46a56f9a4e8bd247f05",
        "461c96edf8f158459abb0bdcbdbb1ee68e63fd1fc211081c6a30cd9005bb3fe7",
    ),
    "Darwin_x86_64": (
        "x86_64-apple-darwin",
        "4e647d2deb152aca1e987f225cf42b080b991dd98f3bce4027ef95446d982ac3",
        "64c2561f29dd66931444e6ffbf83db00b64c7993ea03b9080c7840f94957a3e8",
    ),
    "Linux_arm64": (
        "aarch64-unknown-linux-musl",
        "4be21b21ec9699af4d330b224aeba8a41d41d8f5b351ca2da8a9ea2bdc36380f",
        "c2186d626995175f51927d895e2a596dd2cf9da3be076349a39a20e7e0562b1b",
    ),
    "Linux_x86_64": (
        "x86_64-unknown-linux-musl",
        "fa21e2fc70046fcfd0e43e5e4613873ab799aff3d9dc8559c00d31b270e417d0",
        "73322553fcadde34cb79b8f889d97f08065d9eb33d54aa99a14500fd3c3def02",
    ),
}


def install(repo, version, archive, digest):
    name = repo.split("/")[1]
    url = f"https://github.com/{repo}/releases/download/v{version}/{archive}.tar.gz"
    with tempfile.TemporaryDirectory(dir=TOOLS) as temp:
        path = Path(temp) / "download"
        subprocess.run(["curl", "-fsSL", "--retry", "3", "-o", path, url], check=True)
        if hashlib.sha256(path.read_bytes()).hexdigest() != digest:
            raise ValueError(f"{name} checksum mismatch")
        with tarfile.open(path) as tar:
            binary, = [m for m in tar if m.isfile() and Path(m.name).name == name]
            dest = Path(temp) / name
            with tar.extractfile(binary) as src, dest.open("wb") as out:
                shutil.copyfileobj(src, out)
            dest.chmod(0o755)
            dest.replace(TOOLS / name)


if __name__ == "__main__":
    TOOLS.mkdir(parents=True, exist_ok=True)
    target = platform.system() + "_" + platform.machine().replace("aarch64", "arm64")
    triple, cliff, releaser = DIGESTS[target]
    install("orhun/git-cliff", CLIFF, f"git-cliff-{CLIFF}-{triple}", cliff)
    if "--cliff-only" not in sys.argv:
        install("goreleaser/goreleaser", RELEASER, f"goreleaser_{target}", releaser)
