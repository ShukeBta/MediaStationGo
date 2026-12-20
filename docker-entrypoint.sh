#!/bin/sh
set -eu

# Docker --user / Compose user: already selected the process identity.
# Only an entrypoint started as root can prepare ownership and drop privilege.
current_uid="$(id -u)"
if [ "$current_uid" = "0" ]; then
  run_uid="${PUID:-$(id -u mediastation 2>/dev/null || echo 1000)}"
  run_gid="${PGID:-$(id -g mediastation 2>/dev/null || echo 1000)}"
else
  current_gid="$(id -g)"
  run_uid="${PUID:-$current_uid}"
  run_gid="${PGID:-$current_gid}"
fi

case "$run_uid" in
  ''|*[!0-9]*)
    echo "PUID must be a numeric uid, got: $run_uid" >&2
    exit 1
    ;;
esac

case "$run_gid" in
  ''|*[!0-9]*)
    echo "PGID must be a numeric gid, got: $run_gid" >&2
    exit 1
    ;;
esac

if [ "$current_uid" != "0" ]; then
  if [ "$run_uid:$run_gid" != "$current_uid:$current_gid" ]; then
    echo "PUID/PGID ($run_uid:$run_gid) differ from the container user ($current_uid:$current_gid); remove them or match the container user." >&2
    exit 1
  fi
  exec mediastation-go
fi

if [ "$run_uid" = "0" ]; then
  exec mediastation-go
fi

chown -R "$run_uid:$run_gid" /data /cache 2>/dev/null || true
chown "$run_uid:$run_gid" /media 2>/dev/null || true

exec su-exec "$run_uid:$run_gid" mediastation-go
