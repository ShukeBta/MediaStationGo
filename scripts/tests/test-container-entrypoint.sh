#!/bin/sh
# Exercise the shipped entrypoint without touching system paths or changing UID.
set -eu
entry="$(cd "$(dirname "$0")/../.." && pwd)/docker-entrypoint.sh"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
export TRACE="$tmp/calls"
export PATH="$tmp:$PATH"
cat >"$tmp/id" <<'EOF'
#!/bin/sh
case "$*" in
  -u) echo "$TEST_UID";;
  -g) echo "$TEST_GID";;
  '-u mediastation') echo 100;;
  '-g mediastation') echo 101;;
  *) exit 1;;
esac
EOF
cat >"$tmp/mediastation-go" <<'EOF'
#!/bin/sh
echo app >>"$TRACE"
EOF
cat >"$tmp/su-exec" <<'EOF'
#!/bin/sh
echo "su-exec $*" >>"$TRACE"
EOF
cat >"$tmp/chown" <<'EOF'
#!/bin/sh
echo "chown $*" >>"$TRACE"
EOF
chmod +x "$tmp/id" "$tmp/mediastation-go" "$tmp/su-exec" "$tmp/chown"
unset PUID PGID
check() {
  uid=$1 gid=$2 expected=$3 calls=$4 message=$5
  shift 5
  : >"$TRACE"
  rc=0
  env TEST_UID="$uid" TEST_GID="$gid" "$@" sh "$entry" >"$tmp/out" 2>&1 || rc=$?
  if [ "$rc" != "$expected" ] || [ "$(cat "$TRACE")" != "$calls" ] || { [ -n "$message" ] && ! grep -Fq "$message" "$tmp/out"; }; then
    echo "unexpected startup result: uid=$uid gid=$gid args=$*, exit=$rc; expected=$expected" >&2
    cat "$tmp/out" "$TRACE" >&2
    exit 1
  fi
}
root_calls() {
  printf '%s\n' "chown -R $1 /data /cache" "chown $1 /media" "su-exec $1 mediastation-go"
}
check 1007 1008 0 app ''
check 1007 1008 0 app '' PUID=1007 PGID=1008
check 1007 1008 1 '' 'differ from the container user' PGID=123
check 1007 1008 1 '' 'differ from the container user' PUID=0
check 1007 1008 1 '' 'PUID must be a numeric uid' PUID=abc
check 0 0 0 "$(root_calls 100:101)" ''
check 0 0 0 "$(root_calls 2000:2010)" '' PUID=2000 PGID=2010
check 0 0 1 '' 'PGID must be a numeric gid' PGID=a
check 0 0 0 app '' PUID=0 PGID=0
echo "9 entrypoint cases passed."
