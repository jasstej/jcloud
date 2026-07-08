#!/bin/sh

set -e

PORT=${JCLOUD_PORT:-$(jq -r .port /config/settings.json)}
ADDRESS=${JCLOUD_ADDRESS:-$(jq -r .address /config/settings.json)}
ADDRESS=${ADDRESS:-localhost}

wget -q --spider http://$ADDRESS:$PORT/health || exit 1
