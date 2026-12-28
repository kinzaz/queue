#!/usr/bin/env python3
"""Check both Linux architectures in a Buildx OCI archive without extracting it."""

import json
import re
import sys
import tarfile


REQUIRED = {("linux", "amd64"), ("linux", "arm64")}
DIGEST = re.compile(r"sha256:([0-9a-f]{64})\Z")


def platforms_in_archive(path):
    found = set()
    visited = set()

    with tarfile.open(path) as archive:
        members = {
            member.name.removeprefix("./"): member
            for member in archive.getmembers()
            if member.isfile()
        }

        def read_json(name):
            member = members[name]
            with archive.extractfile(member) as stream:
                return json.load(stream)

        def read_digest(digest):
            match = DIGEST.fullmatch(digest)
            if not match:
                raise ValueError(f"Unsupported OCI digest: {digest}")
            return read_json(f"blobs/sha256/{match.group(1)}")

        def record(platform):
            if platform and platform.get("os") == "linux":
                found.add((platform["os"], platform["architecture"]))

        def visit(document):
            for descriptor in document.get("manifests", []):
                record(descriptor.get("platform"))
                digest = descriptor["digest"]
                if digest not in visited:
                    visited.add(digest)
                    visit(read_digest(digest))

            config = document.get("config")
            if config:
                record(read_digest(config["digest"]))

        visit(read_json("index.json"))

    return found


def main(paths):
    if not paths:
        raise ValueError("Usage: check_oci_platforms.py ARCHIVE [ARCHIVE ...]")

    for path in paths:
        found = platforms_in_archive(path)
        print(f"{path}: {', '.join('/'.join(p) for p in sorted(found)) or '(none)'}")
        missing = REQUIRED - found
        if missing:
            raise ValueError(f"Missing platforms in {path}: {sorted(missing)}")


if __name__ == "__main__":
    try:
        main(sys.argv[1:])
    except (KeyError, OSError, ValueError, json.JSONDecodeError) as error:
        print(error, file=sys.stderr)
        sys.exit(1)
