#!/bin/bash
# Acts like visitors. Prints who answered each page.
show() {
  answer=$(curl -s -o /dev/null -w "%{http_code} %header{x-theseus-version}" "localhost:8090$1")
  if [ "${answer%% *}" = 200 ]; then color=32; mark="ok  "; else color=31; mark="FAIL"; fi
  printf "\033[%sm%-11s %s %-9s\033[0m   " $color "$1" "$mark" "$answer"
}
while true; do
  show /reports
  show /campaigns
  echo
  sleep 0.4
done