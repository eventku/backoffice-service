#!/usr/bin/env bash
# Dijalankan di server oleh .github/workflows/ci-cd.yml lewat:
#
#	ssh host 'bash -s -- <deploy_path> <service> <release_id> <health_url>' < deploy/remote-deploy.sh
#
# Layout di server:
#
#	<deploy_path>/shared/.env              config produksi, dibuat manual, tidak pernah disentuh CI
#	<deploy_path>/releases/<sha>/          binary app + migrate per rilis
#	<deploy_path>/current -> releases/<sha>
#
# Health check gagal = symlink current dikembalikan ke rilis sebelumnya. Migration
# yang sudah jalan TIDAK di-rollback, jadi migration harus backward compatible.
set -euo pipefail

DEPLOY_PATH=$1
SERVICE=$2
RELEASE=$3
HEALTH_URL=$4
KEEP_RELEASES=${KEEP_RELEASES:-5}

RELEASES_DIR="$DEPLOY_PATH/releases"
RELEASE_DIR="$RELEASES_DIR/$RELEASE"
SHARED_DIR="$DEPLOY_PATH/shared"
CURRENT_LINK="$DEPLOY_PATH/current"
ARCHIVE="$RELEASES_DIR/$RELEASE.tar.gz"

if [[ ! -f "$SHARED_DIR/.env" ]]; then
	echo "::error::$SHARED_DIR/.env belum ada, buat dulu dari .env.example"
	exit 1
fi

PREVIOUS=$(readlink -f "$CURRENT_LINK" 2>/dev/null || true)

rm -rf "$RELEASE_DIR"
mkdir -p "$RELEASE_DIR"
tar -xzf "$ARCHIVE" -C "$RELEASE_DIR"
rm -f "$ARCHIVE"

# app & migrate sama-sama baca .env dari working directory (config.InitEnv).
echo "==> migrate up"
(cd "$SHARED_DIR" && "$RELEASE_DIR/migrate" up)

switch_to() {
	ln -sfn "$1" "$CURRENT_LINK.tmp"
	mv -Tf "$CURRENT_LINK.tmp" "$CURRENT_LINK"
	sudo -n systemctl restart "$SERVICE"
}

healthy() {
	for _ in $(seq 1 15); do
		if curl -fsS --max-time 2 "$HEALTH_URL" >/dev/null 2>&1; then
			return 0
		fi
		sleep 2
	done
	return 1
}

echo "==> switch ke $RELEASE"
switch_to "$RELEASE_DIR"

if ! healthy; then
	echo "::error::health check $HEALTH_URL gagal setelah deploy $RELEASE"
	journalctl -u "$SERVICE" -n 50 --no-pager 2>/dev/null || true

	if [[ -n "$PREVIOUS" && -d "$PREVIOUS" && "$PREVIOUS" != "$RELEASE_DIR" ]]; then
		echo "==> rollback ke $(basename "$PREVIOUS")"
		switch_to "$PREVIOUS"
	fi
	exit 1
fi

echo "==> $SERVICE sehat, bersihkan rilis lama (simpan $KEEP_RELEASES)"
current=$(basename "$(readlink -f "$CURRENT_LINK")")
# grep exit 1 kalau cuma ada rilis current (deploy pertama), jangan sampai kena pipefail.
ls -1t "$RELEASES_DIR" | { grep -vxF "$current" || true; } | tail -n +"$KEEP_RELEASES" |
	while read -r old; do rm -rf -- "${RELEASES_DIR:?}/$old"; done
