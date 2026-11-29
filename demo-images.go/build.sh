
cd $( dirname $0 )

pwd
set -x
~/scripts/time.py ./mutiple-builds.sh --variants scratch,alpine,debian --platforms linux/amd64,linux/arm64 --groups k8s,docker


