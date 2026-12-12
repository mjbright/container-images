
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
    #
    #  Based on: https://www.google.com/search?q=distroless&sca_esv=07fdf34ac10a732f&rlz=1C5CHFA_enFR984FR984&sxsrf=AKL5yDi10_0jDXWRqfB7CAoRuN0P0XqdkA%3A1796321576668&source=chrome.ob&fbs=ACAhTvwdifjn2dKXmjtOfBxVFl_koHVe5RLSnJlTH2QYaq_YVdLmrLcUHX_SwxOCJnubtIIfkFBtNyvuNluxGIMJwZYVMqv6rIn83-ZO10wQYTBLYt67I6micTtOxzTPp7btFeLLeGmBzuwVbIAq6KlKEP85uEz-SL0kBjdzyEyq4UuSXV0KhXgaS9z8dhkK7tQUv30_ref-&aep=1&ntc=1&cs=0&sa=X&sqi=2&ved=2ahUKEwib5eqr67eYAxV3UaQEHViyHlMQ2J8OegQIFxAD&biw=1512&bih=828&dpr=2&mstk=AUtExfBYY9vTPIC-N9FIuiz9vhqikOFQD5v3HXXTb_gB-1Md7yF-7EZTIP2eCzqMwyytgXRGRqCseLdd-BApAdf_GJcb5F3KnyE-KCNY38dVdGvUdHnGHqw5UgFeIFG4ss_nk1KiGlwkWAmMgEWXDWT77kW3q17Tpk5l9IzE1lXluBFB48-Q0bvqQRt8TvULt2Ft0SWAfmLAAYxhrppvlmw9N4kym67yycsrYz_-F01abFWGon85dOZ-ykwTtkSAlX0XJ6A16iGT5nn3UQh1gUAK8p3RVcTD6fgjwHGDqT0iNJe0N0Q0vStOrfYsJmzJHnnA6YO8NUNsV0ZKVg&csuir=1&mtid=NdcRa8jpJOmB9u8Plq-f-Qw&udm=50
    # - distroless is not interesting for my demo images
    # - it provides - certs for outgoing TLS, Tzone, nonroot
    VARIANTS="distroless"; VERSIONS="1"; GRPS="k8s"
    BUILD; exit;;
  -q|-qu*) # quick: To run a quick test build for k8s-demo:debian1:
    VARIANTS="debian"; VERSIONS="1"; GRPS="k8s"
    BUILD; exit;;
  *) # Normal build with defaults:
    pwd
    BUILD; exit;;
esac

