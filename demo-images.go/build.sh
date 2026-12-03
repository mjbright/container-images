
cd $( dirname $0 )

# To run a quick test build for k8s-demo:debian1:
if [ "$1" = "-q" ]; then
  VARIANTS="scratch,alpine,debian"
  PLATFORMS="linux/amd64,linux/arm64"
  VERSIONS="1,2,3,4,5,6"
  GROUPS="k8s,docker"

  VARIANTS="debian"
  PLATFORMS="linux/amd64,linux/arm64"
  VERSIONS="1"
  GROUPS="k8s"
  set -x
  ~/scripts/time.py ./mutiple-builds.sh --variants $VARIANTS --platforms $PLATFORMS \
                                        --groups $GROUPS     --versions $VERSIONS
  exit
fi

pwd
set -x
~/scripts/time.py ./mutiple-builds.sh --variants scratch,alpine,debian --platforms linux/amd64,linux/arm64 --groups k8s,docker --versions 1,2,3,4,5,6


