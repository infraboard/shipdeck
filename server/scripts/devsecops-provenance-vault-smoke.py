#!/usr/bin/env python3
"""Local dev proof for provenance signing/verification using Vault Transit (fixed dev key).

Not an OIDC keyless setup and not a ShipDeck evidence writer yet; it proves the local SLSA
statement -> sign -> verify path before wiring the provenance_verifier Job to the Artifact API.
"""
import base64
import hashlib
import json
import os
import sys
import urllib.error
import urllib.request

ADDR = os.environ.get("VAULT_ADDR", "http://127.0.0.1:8200").rstrip("/")
TOKEN = os.environ.get("VAULT_TOKEN", "devops-root")
KEY = os.environ.get("SHIPDECK_PROVENANCE_KEY", "shipdeck-provenance")


def call(method, path, body=None):
    data = None if body is None else json.dumps(body).encode()
    headers = {"X-Vault-Token": TOKEN}
    if data is not None:
        headers["Content-Type"] = "application/json"
    req = urllib.request.Request(ADDR + path, data=data, method=method, headers=headers)
    try:
        with urllib.request.urlopen(req, timeout=15) as r:
            return r.status, json.loads(r.read() or b"{}")
    except urllib.error.HTTPError as e:
        return e.code, json.loads(e.read() or b"{}")


def main():
    st, _ = call("POST", "/v1/sys/mounts/transit", {"type": "transit"})
    if st not in (200, 204, 400):
        raise SystemExit(f"enable transit failed: {st}")
    st, out = call("POST", f"/v1/transit/keys/{KEY}", {"type": "ed25519"})
    if st not in (200, 204):
        # key already exists is acceptable for local reruns
        st2, out2 = call("GET", f"/v1/transit/keys/{KEY}")
        if st2 != 200:
            raise SystemExit(f"create key failed: {st} {out}")
    subject_digest = "sha256:" + hashlib.sha256(b"shipdeck-local-provenance-smoke").hexdigest()
    statement = {
        "_type": "https://in-toto.io/Statement/v1",
        "subject": [{"name": "shipdeck-local-provenance-smoke", "digest": {"sha256": subject_digest.split(":", 1)[1]}}],
        "predicateType": "https://slsa.dev/provenance/v1",
        "predicate": {"buildDefinition": {"buildType": "local-smoke"}, "runDetails": {"builder": {"id": "shipdeck-dev-builder@local"}}},
    }
    payload = json.dumps(statement, sort_keys=True, separators=(",", ":")).encode()
    b64 = base64.b64encode(payload).decode()
    st, out = call("POST", f"/v1/transit/sign/{KEY}", {"input": b64})
    if st != 200:
        raise SystemExit(f"sign failed: {st} {out}")
    sig = out.get("data", {}).get("signature")
    st, out = call("POST", f"/v1/transit/verify/{KEY}", {"input": b64, "signature": sig})
    ok = st == 200 and out.get("data", {}).get("valid") is True
    st2, out2 = call("POST", f"/v1/transit/verify/{KEY}", {"input": base64.b64encode(payload + b" ").decode(), "signature": sig})
    tampered = st2 == 200 and out2.get("data", {}).get("valid") is True
    print(json.dumps({"key": KEY, "predicate_type": statement["predicateType"], "subject_digest": subject_digest,
                      "signed": bool(sig), "verified": ok, "tampered_verified": tampered}, ensure_ascii=False))
    if not ok or tampered:
        raise SystemExit(1)


if __name__ == "__main__":
    main()
