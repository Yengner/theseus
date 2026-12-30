#!/bin/bash
# Starts everything for the demo. Ctrl+C stops it all.
cd "$(dirname "$0")/.." || exit 1

for port in 7070 8090 3001 3002; do
  if lsof -nP -iTCP:$port -sTCP:LISTEN >/dev/null 2>&1; then
    echo "Port $port is busy. Stop what's using it first."
    exit 1
  fi
done

rm -rf demo/run && mkdir demo/run
go build -o demo/run/ ./cmd/theseus-hub ./cmd/theseus-router ./cmd/fakeapp ./cmd/theseus || exit 1
cd demo/run || exit 1
./theseus key || exit 1

./theseus-hub -db demo.db 2>/dev/null &
echo $! > hub.pid
./fakeapp -port 3002 2>/dev/null &
echo $! > old.pid
./fakeapp -port 3001 2>/dev/null &
echo $! > new.pid
trap 'kill $(cat hub.pid old.pid new.pid) 2>/dev/null' EXIT

sleep 1
clear
./theseus-router -map ../map.json