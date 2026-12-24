#!/bin/sh
set -e
version=0.76.0-1
export CGO_ENABLED=0 GOFLAGS="-trimpath -buildvcs=false" GOAMD64=v1 GOTOOLCHAIN=local SOURCE_DATE_EPOCH=1767225600
apk add -q --no-progress tar
cd /src
out=/tmp/fzf-arabic
mkdir -p "$out/licenses"
go build -ldflags "-s -w -X main.version=0.76.0 -X main.revision=arabic" -o "$out/fzf-arabic" .
cp LICENSE "$out/licenses/fzf.txt"
cp "$(go env GOROOT)/LICENSE" "$out/licenses/go.txt"
go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Dir}}{{end}}{{end}}' . | sort -u | while read -r name place; do
  cp "$place"/LICENSE* "$out/licenses/$(echo "$name" | tr / -).txt"
done
chmod -R u=rwX,go=rX "$out"
cd /tmp
tar --sort=name --mtime=@$SOURCE_DATE_EPOCH --owner=0 --group=0 --numeric-owner -cf - fzf-arabic | gzip -9n > "/out/fzf-arabic-$version-x86_64.tar.gz"
