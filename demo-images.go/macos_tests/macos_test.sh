
cd $(dirname $0)/..

echo "Testing in folder: $(pwd)"
set -x
export PICTURE_COLOUR=blue
export PICTURE_PATH_BASE=static/img.kubernetes/kubernetes_blue
export IMAGE_VERSION=1
export IMAGE_NAME_VERSION=one
set +x

echo "Launching binary: now use 'curl -s 127.0.0.1:80' from another terminal"
set -x
./macos_tests/demo-images
exit 250

#ARG DATE_VERSION=unknown
#ARG BUILD_INFO="local build"
#ARG SOURCE_REVISION=unknown
#ARG SOURCE_URL=""
#ENV IMAGE_NAME_VERSION=${IMAGE_NAME_VERSION} \
    #IMAGE_VERSION=${IMAGE_VERSION} \
    #PICTURE_COLOUR=${PICTURE_COLOUR} \
    #PICTURE_PATH_BASE=${PICTURE_PATH_BASE} 

