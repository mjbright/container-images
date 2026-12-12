
# ARCH=amd64
# OS=linux

ARCH=arm64
OS=darwin

cd $(dirname $0)/../

die() { set +x; echo "$0: die - $*" >&2; exit 1; }

echo "Building in folder: $(pwd)"
set -x
env GOOS=$OS GOARCH=$ARCH go build ||
    die "Build failed"

[ -f demo-images ] && {
    mv demo-images macos/
    ls -al macos/demo-images
}

