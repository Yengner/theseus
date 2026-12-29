#!/bin/bash
# Ships a new version where reports is broken.
cd "$(dirname "$0")/run" || exit 1
kill "$(cat new.pid)"
./fakeapp -port 3001 -break /reports 2>/dev/null &
echo $! > new.pid
echo "Shipped a new version. Reports is broken in it."