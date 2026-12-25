# Only inside the pinned non-root, offline container, on fresh tmpfs.
set -eu
test "$(id -u)" = 65534
test "$(pwd)" = /tmp
test "$(stat -f -c %T .)" = tmpfs
umask 077
head -c "$4" >payload
tar xf payload
printf '%s  forge\n' "$1" | sha256sum -c - >/dev/null
mkdir control state
: >control/denied
chmod 000 control/denied
echo sample > control/sample
case "$2" in
  parent) work=/tmp/demo ;;
  independent) mkdir workspace; work=/tmp/workspace ;;
  *) exit 1 ;;
esac
trace() {
  log=$1
  shift
  env -i /usr/bin/strace -f -yy -s 256 -e trace=%file,%network,%process,%desc \
    -o "/tmp/$log" "$@" </dev/null
}
calibrate() {
  trace "$1" /bin/sh -ec '/bin/ls control; read line <control/sample; echo "$line" > control/out; if (read line <control/denied) 2>/dev/null; then exit 1; fi; ! /usr/bin/nc -w 1 127.0.0.1 1' >/dev/null || return 1
  cmp -s control/sample control/out
}
snapshot() {
  find "$1" -exec stat -c '%d %i %a %F %s %n' {} \; > entries
  find "$1" -type f -exec sha256sum {} \; >> entries
  sort entries > "$2"
}
capture() {
  snapshot demo "$1.source"
  snapshot state "$1.state"
  if [ "$work" = /tmp/demo ]; then
    test ! -e demo/.tforge
    echo absent > "$1.destination"
  else
    snapshot workspace "$1.destination"
  fi
}
uname -srvm > environment
stat -f -c %T . >> environment
sha256sum /usr/bin/strace >> environment
# The host validates the actual opening trace before releasing discovery.
printf '%s %s %s %s\n' "$3" "$2" "$work" "$1" >binding
calibrate before
capture pre
sha256sum binding before environment pre.source pre.state pre.destination >seal
wc -c <before
cat before
read -r -t 30 decision
test "$decision" = "$3"
status=0
(
  cd "$work" || exit 125
  pwd -P > /tmp/cwd
  trace candidate /tmp/forge discover --repo demo/app=/tmp/demo/app \
    --repo demo/api=/tmp/demo/api --format json
) >out 2>err || status=$?
printf '%s\n' "$status" >status
# Preserve the subject evidence even if later collection is incomplete.
sha256sum cwd candidate out err status >>seal || :
capture post || :
closing=0
calibrate after || closing=$?
printf '%s\n' "$closing" >closing
sha256sum post.source post.state post.destination after closing >>seal || :
tar cf - before candidate after pre.* post.* out err status environment binding cwd seal closing
