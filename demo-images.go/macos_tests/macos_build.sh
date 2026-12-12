
# ARCH=amd64
# OS=linux

ARCH=arm64
OS=darwin

cd $(dirname $0)/../

echo "Building in folder: $(pwd)"
set -x
env GOOS=$OS GOARCH=$ARCH go build

mv demo-images macos_tests

