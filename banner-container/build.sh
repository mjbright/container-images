#!/usr/bin/env bash

#BUILDER=podman
BUILDER=docker
ACCOUNT=mjbright
ARCH="linux/amd64,linux/arm64"

[ -f ~/.cbuild ] && { echo "source ~/.cbuild"; source ~/.cbuild; }
[ -f   .cbuild ] && { echo "source   .cbuild"; source   .cbuild; }

VERSIONS=6

CACHE="--no-cache"

die() {
    echo "$0: die - $*" >&2
    exit 1
}

build_image() {
    TXT_IMAGE=$1; shift
    PNG_IMAGE=$1; shift
    IMAGE_NAME_VERSION=$1; shift
    LIVENESS=$1; shift
    READINESS=$1; shift
    # e.g. build_image "docker_blue.txt"   "docker_blue.png"   $ACCOUNT/docker-demo:1 "OK" "OK"

    IMAGE_VERSION=${IMAGE_NAME_VERSION#*:}

    echo; echo "---- Building image $IMAGE_NAME_VERSION [VERSION:$IMAGE_VERSION] for $ARCH"

    sed -e "s/TEMPLATE_REPLACE_LOGO/$TXT_IMAGE/" \
        -e "s?TEMPLATE_IMAGE_NAME_VERSION?$IMAGE_NAME_VERSION?" \
        -e "s/TEMPLATE_IMAGE_VERSION/$IMAGE_VERSION/" \
        -e "s/TEMPLATE_LIVENESS/$LIVENESS/" \
        -e "s/TEMPLATE_READINESS/$READINESS/" \
        demo-main-go.tmpl > main.go

    IMAGE_NAME=${IMAGE_NAME_VERSION%:*}
    USE_IMAGE_NAME=$(echo $IMAGE_NAME | sed -e 's?/?_?g')
    #echo "IMAGE_NAME_VERSION=${IMAGE_NAME_VERSION} IMAGE_NAME=${IMAGE_NAME} USE_IMAGE_NAME=${USE_IMAGE_NAME}"
    mkdir -p tmp
    DEST=tmp/main_${USE_IMAGE_NAME}_${IMAGE_VERSION}.go
    echo cp -a main.go $DEST
    cp -a main.go $DEST
    #exit 0

    sed "s/REPLACE_LOGO/$PNG_IMAGE/" templates/index.html.tmpl.tmpl > templates/index.html.tmpl

    set -x
    $BUILDER build $CACHE --platform $ARCH -t $IMAGE_NAME_VERSION .
    set +x
}

################################################################################
# Main:

# build_image "hello1_yellow.txt"  "hello_yellow.jpg"  $ACCOUNT/banner:hello1 "OK" "OK"
# build_image "quiz_blue.txt"      "quiz_blue.png"     $ACCOUNT/banner:quiz   "OK" "OK"
# build_image "vote_green.txt"     "vote_green.png"    $ACCOUNT/banner:vote   "OK" "OK"
# build_image "404_red.txt"        "404_red.jpg"       $ACCOUNT/banner:404    "OK" "OK"

# exit

$BUILDER login
$BUILDER push --platform $ARCH $ACCOUNT/banner:hello1
$BUILDER push --platform $ARCH $ACCOUNT/banner:quiz
$BUILDER push --platform $ARCH $ACCOUNT/banner:vote
$BUILDER push --platform $ARCH $ACCOUNT/banner:404

exit

