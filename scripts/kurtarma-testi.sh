#!/usr/bin/env bash
# Sadece Üye 3 testleri. Proje verilerine ve çalışan kümeye bağlanmaz.
set -euo pipefail
cd "$(dirname "$0")/.."
bin=$(mktemp -d)
trap 'rm -f "$bin"/{koordinator,dugum,sahte-embedder,surec,disktest}; rmdir "$bin"' EXIT
kaynak=$bin
if command -v cygpath >/dev/null; then
    kaynak=$(cygpath -m "$bin")
    export MSYS_NO_PATHCONV=1
fi
export GOOS=linux CGO_ENABLED=0
go build -o "$kaynak/" ./cmd/koordinator ./cmd/dugum ./cmd/sahte-embedder
go test -c -o "$kaynak/disktest" ./dugum
go test -tags entegrasyon -c -o "$kaynak/surec" ./koordinator
docker run --rm --init --network none -v "$kaynak:/test:ro" alpine:3.22 sh -ec '
    export PATH="/test:$PATH"
    disktest -test.v
    surec -test.v -test.timeout=10m
'
