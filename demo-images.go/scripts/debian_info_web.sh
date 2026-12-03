#!/usr/bin/env bash

# Args: -web: Launch web server, or just show info:
WEB_SERVER=1
[ "$1" = "-info-only" ] && WEB_SERVER=0

echo; echo "Linux Kernel Namespaces for this container:"
lsns

echo; echo "My User / group id in this container:"
id

# Detect if we have a readOnlyRootFilesystem (set via securityContext):
mount | grep -m1 'overlay on / type overlay (ro' && {
    echo; echo "Look - I can't write to the root filesystem (under /):"
    touch /root/not-allowed.txt

    [ $WEB_SERVER -ne 0 ] && echo; echo "Look - but I can write to my mounted volume (under /var/log):"
}

[ $WEB_SERVER -ne 0 ] && /app/demo-binary -L 0 -R 0 -l 80 2>&1 | tee -a /var/log/server.log

/bin/sleep infinity


