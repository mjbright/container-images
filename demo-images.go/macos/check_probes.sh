
FORMAT() {
    grep -iE "OK|Pass|fail|HTTP/.* " | python3 -c '
        a=input()
        b=input()
        if a.startswith("< "): a=a[2:]
        print(f"{b:14} {a}")
'
}

CHECK() {
    curl -v  127.0.0.1:80/startz |& grep -iE "OK|Pass|fail|HTTP/.* " | FORMAT
    curl -v  127.0.0.1:80/readyz |& grep -iE "OK|Pass|fail|HTTP/.* " | FORMAT
    curl -v  127.0.0.1:80/healthz |& grep -iE "OK|Pass|fail|HTTP/.* " | FORMAT

}

CHECK1() {
    curl -v  127.0.0.1:80/startz |& grep -iE "OK|Pass|fail|HTTP/.* "  | FORMAT
    curl -v  127.0.0.1:80/readyz |& grep -iE "OK|Pass|fail|HTTP/.* "  | FORMAT
    curl -v  127.0.0.1:80/healthz |& grep -iE "OK|Pass|fail|HTTP/.* "  | FORMAT
}

if [ "$1" = "-loop" ]; then
    while true; do
        echo "---- $(date) ----------------------------------------------------------------------"
        CHECK
        sleep 1
    done
fi

CHECK1
