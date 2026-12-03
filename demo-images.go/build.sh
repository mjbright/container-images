
cd $( dirname $0 )

BUILD() {
  set -x
  ~/scripts/time.py ./mutiple-builds.sh --variants $VARIANTS --platforms $PLATFORMS \
                                        --groups $GRPS       --versions $VERSIONS
  set +x
}

# Defaults:
VARIANTS="scratch,alpine,debian"
PLATFORMS="linux/amd64,linux/arm64"
VERSIONS="1,2,3,4,5,6"
GRPS="k8s,docker"

case "$1" in
  -dl|-dis*) # Distroless Experiment: output of     sudo ctr images ls | awk '{ printf "%20s %5s %3s\n", $1, $4, $5 }'
    # REF                                       SIZE
    # docker.io/mjbright/k8s-demo:1              3.6 MiB # scratch
    # docker.io/mjbright/k8s-demo:d1             4.4 MiB # distroless (no shell) - how is it better than scratch, what are contents ?
    # docker.io/mjbright/k8s-demo:alpine1       18.2 MiB
    # docker.io/mjbright/k8s-demo:debian1       84.6 MiB
    VARIANTS="distroless"; VERSIONS="1"; GRPS="k8s"
    BUILD; exit;;
  -q|-qu*) # quick: To run a quick test build for k8s-demo:debian1:
    VARIANTS="debian"; VERSIONS="1"; GRPS="k8s"
    BUILD; exit;;
  *) # Normal build with defaults:
    pwd
    BUILD; exit;;
fi

