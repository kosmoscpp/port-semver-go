#!/usr/bin/env python3

import argparse
import json
import random
import string
import subprocess
import sys

try:
    import semver as pysemver
except ImportError:
    print("pip install semver first", file=sys.stderr)
    sys.exit(1)


class GoBridge:
    """It Talks to the compiled Go binary over stdin/stdout, one JSON line each way."""

    def __init__(self, binary_path):
        self.proc = subprocess.Popen(
            [binary_path],
            stdin=subprocess.PIPE,
            stdout=subprocess.PIPE,
            text=True,
            bufsize=1,
        )

    def call(self, op, **kwargs):
        req = {"op": op, **kwargs}
        self.proc.stdin.write(json.dumps(req) + "\n")
        self.proc.stdin.flush()
        line = self.proc.stdout.readline()
        return json.loads(line)

    def close(self):
        self.proc.stdin.close()
        self.proc.wait(timeout=5)


# --- Version string generators -------------------------------------------

def gen_valid_version(rng):
    major, minor, patch = rng.randint(0, 50), rng.randint(0, 50), rng.randint(0, 50)
    s = f"{major}.{minor}.{patch}"
    if rng.random() < 0.5:
        idents = []
        for _ in range(rng.randint(1, 3)):
            if rng.random() < 0.5:
                idents.append(str(rng.randint(0, 20)))
            else:
                idents.append("".join(rng.choices(string.ascii_letters + "-", k=rng.randint(1, 6))))
        s += "-" + ".".join(idents)
    if rng.random() < 0.3:
        s += "+" + "".join(rng.choices(string.ascii_letters + string.digits + "-", k=rng.randint(1, 8)))
    return s


def gen_adversarial_version(rng):
    """Malformed / edge-case strings — leading zeros, empty parts, junk."""
    templates = [
        lambda: f"0{rng.randint(1,9)}.0.0",       # leading zero
        lambda: f"{rng.randint(0,9)}.{rng.randint(0,9)}",  # missing patch
        lambda: f"{rng.randint(0,9)}.{rng.randint(0,9)}.{rng.randint(0,9)}.{rng.randint(0,9)}",  # extra part
        lambda: "v" + gen_valid_version(rng),      # leading v
        lambda: gen_valid_version(rng) + " ",      # trailing space
        lambda: "-1.0.0",
        lambda: "",
        lambda: "1.2.3-",
        lambda: "1.2.3+",
        lambda: "".join(rng.choices(string.printable, k=rng.randint(0, 10))),  # pure junk
    ]
    return rng.choice(templates)()


# --- Comparison helpers ----------------------------------------------------

def check_parse(go, version, log):
    go_resp = go.call("parse", version=version)
    try:
        py_v = pysemver.Version.parse(version)
        py_ok = True
    except ValueError:
        py_ok = False

    if go_resp["ok"] != py_ok:
        log.append({
            "op": "parse", "version": version,
            "go_ok": go_resp["ok"], "py_ok": py_ok, "go_resp": go_resp,
        })
        return

    if py_ok and go_resp["ok"]:
        mismatch = (
            go_resp.get("major") != py_v.major
            or go_resp.get("minor") != py_v.minor
            or go_resp.get("patch") != py_v.patch
            or (go_resp.get("prerelease") or None) != py_v.prerelease
            or (go_resp.get("build") or None) != py_v.build
        )
        if mismatch:
            log.append({
                "op": "parse_fields", "version": version,
                "go": go_resp, "py": vars(py_v) if hasattr(py_v, "__dict__") else str(py_v),
            })


def check_bump(go, version, op, py_method, log):
    go_resp = go.call(op, version=version)
    try:
        py_v = pysemver.Version.parse(version)
        py_result = str(getattr(py_v, py_method)())
        py_ok = True
    except ValueError:
        py_ok = False
        py_result = None

    if go_resp["ok"] != py_ok:
        log.append({"op": op, "version": version, "go_ok": go_resp["ok"], "py_ok": py_ok})
        return
    if py_ok and go_resp.get("result") != py_result:
        log.append({"op": op, "version": version, "go": go_resp.get("result"), "py": py_result})

def check_bump_token(go, version, op, py_method, token, log):
    kwargs = {"version": version}
    if token is not None:
        kwargs["token"] = token
    go_resp = go.call(op, **kwargs)
    try:
        py_v = pysemver.Version.parse(version)
        py_result = str(getattr(py_v, py_method)(token if token is not None else "rc"))
        py_ok = True
    except ValueError:
        py_ok = False
        py_result = None

    if go_resp["ok"] != py_ok:
        log.append({"op": op, "version": version, "token": token, "go_ok": go_resp["ok"], "py_ok": py_ok})
        return
    if py_ok and go_resp.get("result") != py_result:
        log.append({"op": op, "version": version, "token": token, "go": go_resp.get("result"), "py": py_result})

def check_next_version(go, version, token, log):
    for part in ["major", "minor", "patch", "prerelease"]:
        go_resp = go.call("next_version", version=version, part=part, token=token)
        try:
            py_v = pysemver.Version.parse(version)
            py_result = str(py_v.next_version(part, token))
            py_ok = True
        except (ValueError, TypeError) as e:
            py_ok = False
            py_result = None

        if go_resp["ok"] != py_ok:
            log.append({"op": "next_version", "version": version, "part": part, "token": token,
                        "go_ok": go_resp["ok"], "py_ok": py_ok, "go_error": go_resp.get("error")})
            continue
        if py_ok and go_resp.get("result") != py_result:
            log.append({"op": "next_version", "version": version, "part": part, "token": token,
                        "go": go_resp.get("result"), "py": py_result})

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--binary", default="../semverport")
    ap.add_argument("--cases", type=int, default=2000)
    ap.add_argument("--seed", type=int, default=0)
    ap.add_argument("--out", default="mismatches.json")
    args = ap.parse_args()

    rng = random.Random(args.seed)
    go = GoBridge(args.binary)
    log = []

    for i in range(args.cases):
        v = gen_valid_version(rng) if rng.random() < 0.6 else gen_adversarial_version(rng)
        check_parse(go, v, log)
        check_bump(go, v, "bump_major", "bump_major", log)
        check_bump(go, v, "bump_minor", "bump_minor", log)
        check_bump(go, v, "bump_patch", "bump_patch", log)
        for token in ["rc", "", "beta"]:
            check_bump_token(go, v, "bump_prerelease", "bump_prerelease", token, log)
            check_bump_token(go, v, "bump_build", "bump_build", token, log)
            check_next_version(go, v, token, log)
        if i % 500 == 0:
            print(f"...{i}/{args.cases} cases, {len(log)} mismatches so far", file=sys.stderr)

    go.close()

    with open(args.out, "w") as f:
        json.dump(log, f, indent=2)

    print(f"Done. {len(log)} mismatches out of {args.cases} cases. See {args.out}")


if __name__ == "__main__":
    main()
