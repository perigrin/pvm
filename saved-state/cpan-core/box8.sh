#!/bin/bash
# box.sh CMD...: runs CMD as nobody, in a mount, pid and net namespace of its own, with its own /tmp
S=/tmp/claude-0/s/688227450205/scratchpad/fcore; P=/tmp/claude-0/s/688227450205/scratchpad/w/p544
mkdir -p $S/tmp${P#/tmp}
exec unshare -m -p -f -n --propagation private --mount-proc bash -c '
S=$1; P=$2; shift 2
mount --bind $S/t7 $S/tmp/flowtree && mount -o remount,bind,ro $S/tmp/flowtree && mount --bind $P $S/tmp${P#/tmp} && mount -o remount,bind,ro $S/tmp${P#/tmp} && mount --rbind $S/tmp /tmp || exit 99
mount --bind /opt /opt && mount -o remount,bind,ro /opt && mount --bind /home /home && mount -o remount,bind,ro /home || exit 99
python3 -c "import socket,fcntl,struct; s=socket.socket(); fcntl.ioctl(s,0x8914,struct.pack(\"16sH14s\",b\"lo\",0x41,b\"\"))"
ulimit -v ${VMAX:-4000000}; cd /tmp/flowtree/internal/flow || exit 98
setpriv --reuid=65534 --regid=65534 --clear-groups --no-new-privs env HOME=/tmp TMPDIR=/tmp USER=nobody "$@"; exit $?' - $S $P "$@"
