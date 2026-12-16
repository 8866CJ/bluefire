#!/bin/bash
# Block until any build log in ~/logs gains a new "DONE:" or "FAILED" line, print it and exit.
# Run it in the background after starting builds; seen lines are kept in ~/logs/.buildwatch-seen.
seen=~/logs/.buildwatch-seen; touch "$seen"
while true; do
  new=$(cat ~/logs/build*.log 2>/dev/null | sed 's/\x1b\[[0-9;]*m//g' | grep -E 'DONE:|FAILED' | grep -vxF -f "$seen")
  if [ -n "$new" ]; then echo "$new" | tee -a "$seen"; exit 0; fi
  sleep 30
done
