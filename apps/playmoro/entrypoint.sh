#!/bin/sh
set -eu
mkdir -p /data
OVERLAP_DB=/data/overlap.db PORT=8081 /overlap &
PORT=8082 /shadow &
exec /edge
