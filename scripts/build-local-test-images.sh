#!/usr/bin/env bash
# For offline/CI-less environments where Docker Hub is unreachable: assembles one
# image from the HOST toolchains and tags it as all four runtimes. Linux x86-64
# only. Normal setups should use `make images` (runtimes/*/Dockerfile) instead.
set -euo pipefail
ctx=$(mktemp -d); trap 'rm -rf "$ctx"' EXIT
root="$ctx/root"; mkdir -p "$root"/{usr/local/bin,usr/local/lib,usr/bin,bin,work,tmp,opt/types/node_modules/@types,etc}
goroot=$(readlink -f "$(go env GOROOT)"); mkdir -p "$root/usr/local/go"
cp -a "$goroot"/{bin,pkg,src,lib,VERSION,go.env} "$root/usr/local/go/"
py=$(readlink -f "$(command -v python3)"); pyver=$(python3 -c 'import sys;print("python%d.%d"%sys.version_info[:2])')
pylib=$(python3 -c 'import os;print(os.path.dirname(os.__file__))')
mkdir -p "$root/usr/local/lib/$pyver"
(cd "$pylib" && tar --exclude=site-packages --exclude=__pycache__ --exclude=test -cf - .) | tar -xf - -C "$root/usr/local/lib/$pyver"
node=$(readlink -f "$(command -v node)"); cp "$py" "$root/usr/local/bin/python3"; cp "$node" "$root/usr/local/bin/node"
npm install --prefix "$ctx/ts" --ignore-scripts --no-audit --no-fund typescript@5.9.3 @types/node@22.19.1 >/dev/null
cp -a "$ctx/ts/node_modules/typescript" "$root/usr/local/lib/typescript"
ln -s ../lib/typescript/bin/tsc "$root/usr/local/bin/tsc"
cp -a "$ctx/ts/node_modules/@types/node" "$root/opt/types/node_modules/@types/node"
cp -a "$ctx/ts/node_modules/undici-types" "$root/opt/types/node_modules/"
tarbin=/usr/bin/tar; sl=/usr/bin/sleep; envb=/usr/bin/env
cp "$tarbin" "$root/bin/tar"; cp "$sl" "$root/bin/sleep"; cp "$envb" "$root/usr/bin/env"; cp /usr/bin/cp "$root/bin/cp"; cp /usr/bin/rm "$root/bin/rm"
{ ldd "$py" "$node" "$tarbin" "$sl" "$envb" /usr/bin/cp /usr/bin/rm; find "$root/usr/local/lib/$pyver/lib-dynload" -name '*.so' -exec ldd {} +; } 2>/dev/null \
  | grep -o '/[^ )]*\.so[^ )]*' | grep -v "$root" | sort -u | while read -r lib; do
    mkdir -p "$root$(dirname "$lib")"; cp -L "$lib" "$root$lib"; done || true
cat > "$ctx/Dockerfile" <<'D'
FROM scratch
COPY root/ /
ENV PATH=/usr/local/go/bin:/usr/local/bin:/usr/bin:/bin GOCACHE=/gocache CGO_ENABLED=0 GOTOOLCHAIN=local HOME=/tmp
RUN ["/usr/local/go/bin/go", "build", "std"]
D
docker build -q -t goforge-runtime-go "$ctx"
for l in python javascript typescript; do docker tag goforge-runtime-go "goforge-runtime-$l"; done
