#!/usr/bin/env bash
# 从 DaoCloud 公共镜像站在「宿主机」拉层再 docker load。
# Docker Desktop 若开了系统代理（Clash :8001），docker pull 走 Hub/镜像站都会卡死；
# 宿主机 curl 直连 DaoCloud R2 通常几分钟内能下完。
#
# 用法：
#   ./server/scripts/docker-pull-daocloud.sh apache/apisix:3.18.0-debian
set -euo pipefail

REF="${1:-}"
if [[ -z "$REF" || "$REF" == *"://"* ]]; then
  echo "usage: $0 <repo:tag>   e.g. apache/apisix:3.18.0-debian" >&2
  exit 2
fi
REPO="${REF%:*}"
TAG="${REF##*:}"
if [[ "$REPO" == "$TAG" ]]; then
  TAG=latest
fi
ARCH="${DOCKER_PULL_ARCH:-$(uname -m)}"
case "$ARCH" in
  arm64|aarch64) ARCH=arm64 ;;
  x86_64|amd64) ARCH=amd64 ;;
esac

python3 - "$REPO" "$TAG" "$ARCH" <<'PY'
import gzip, hashlib, json, os, shutil, subprocess, sys, tarfile, tempfile, time, urllib.request

REG = "docker.m.daocloud.io"
REPO, TAG, ARCH = sys.argv[1], sys.argv[2], sys.argv[3]
OSN = "linux"

def urlopen(url, headers=None, timeout=30):
    req = urllib.request.Request(url, headers=headers or {})
    return urllib.request.urlopen(req, timeout=timeout)

tok = json.loads(urlopen(
    f"https://m.daocloud.io/auth/token?service=docker.m.daocloud.io&scope=repository:{REPO}:pull",
    timeout=15,
).read())["token"]
H = {
    "Authorization": "Bearer " + tok,
    "Accept": ",".join([
        "application/vnd.oci.image.index.v1+json",
        "application/vnd.docker.distribution.manifest.list.v2+json",
        "application/vnd.oci.image.manifest.v1+json",
        "application/vnd.docker.distribution.manifest.v2+json",
    ]),
}

def get_json(path):
    with urlopen(f"https://{REG}/v2/{REPO}/{path}", headers=H, timeout=30) as r:
        return json.loads(r.read())

mf = get_json(f"manifests/{TAG}")
img = mf
if "manifests" in mf:
    for m in mf["manifests"]:
        plat = m.get("platform") or {}
        if plat.get("os") == OSN and plat.get("architecture") == ARCH:
            img = get_json(f"manifests/{m['digest']}")
            break
    else:
        sys.exit(f"no {OSN}/{ARCH} manifest for {REPO}:{TAG}")

def download_blob(digest, dest):
    u = f"https://{REG}/v2/{REPO}/blobs/{digest}"
    t0 = time.time()
    r = subprocess.run(
        ["curl", "-fsSL", "--max-time", "180", "-H", "Authorization: Bearer " + tok, "-o", dest, u],
        capture_output=True, text=True,
    )
    if r.returncode != 0:
        sys.exit(f"curl blob {digest[7:19]} failed: {r.stderr[-400:]}")
    n = os.path.getsize(dest)
    print(f"  {digest[7:19]} {n/1024/1024:.1f}MB {time.time()-t0:.1f}s", flush=True)

workdir = tempfile.mkdtemp(prefix="daocloud-pull-")
try:
    cfg_path = os.path.join(workdir, "config.json")
    download_blob(img["config"]["digest"], cfg_path)
    layer_files = []
    for i, layer in enumerate(img["layers"]):
        raw = os.path.join(workdir, f"layer-{i}.bin")
        download_blob(layer["digest"], raw)
        mt = layer.get("mediaType") or ""
        layer_tar = os.path.join(workdir, f"layer-{i}.tar")
        with open(raw, "rb") as rf:
            magic = rf.read(2)
        if "gzip" in mt or magic == b"\x1f\x8b":
            with gzip.open(raw, "rb") as gz, open(layer_tar, "wb") as out:
                shutil.copyfileobj(gz, out)
            os.remove(raw)
        else:
            os.rename(raw, layer_tar)
        layer_files.append(layer_tar)

    with open(cfg_path) as f:
        cfg = json.load(f)
    diff_ids, layer_dirs = [], []
    for lt in layer_files:
        h = hashlib.sha256()
        with open(lt, "rb") as f:
            for chunk in iter(lambda: f.read(1024 * 1024), b""):
                h.update(chunk)
        did = h.hexdigest()
        diff_ids.append("sha256:" + did)
        ddir = os.path.join(workdir, did)
        os.makedirs(ddir, exist_ok=True)
        os.rename(lt, os.path.join(ddir, "layer.tar"))
        layer_dirs.append(did)

    cfg.setdefault("rootfs", {})["diff_ids"] = diff_ids
    cfg_bytes = json.dumps(cfg, separators=(",", ":")).encode()
    cfg_name = hashlib.sha256(cfg_bytes).hexdigest() + ".json"
    with open(os.path.join(workdir, cfg_name), "wb") as f:
        f.write(cfg_bytes)

    repo_tags = [f"{REPO}:{TAG}", f"{REG}/{REPO}:{TAG}"]
    with open(os.path.join(workdir, "manifest.json"), "w") as f:
        json.dump([{"Config": cfg_name, "RepoTags": repo_tags, "Layers": [f"{d}/layer.tar" for d in layer_dirs]}], f)

    tar_path = os.path.join(tempfile.gettempdir(), f"daocloud-{REPO.replace('/', '_')}-{TAG}.tar")
    with tarfile.open(tar_path, "w") as tar:
        tar.add(os.path.join(workdir, "manifest.json"), arcname="manifest.json")
        tar.add(os.path.join(workdir, cfg_name), arcname=cfg_name)
        for d in layer_dirs:
            tar.add(os.path.join(workdir, d), arcname=d)
    print("archive", tar_path, flush=True)
finally:
    shutil.rmtree(workdir, ignore_errors=True)

subprocess.check_call(["docker", "load", "-i", tar_path])
os.remove(tar_path)
print(f"loaded {REPO}:{TAG} and {REG}/{REPO}:{TAG}")
PY
