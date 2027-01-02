package main

const help = `Run these inside your app's folder.

Set up
  init                      write theseus.yaml for this app
  update                    add new pages and drop deleted ones
  split <name> <address>    give one page its own feature
  merge <into> <from>...    join features, or rename one
  share <feature>           only let a person switch it (undo: unshare)
  check                     make sure theseus.yaml matches the app
  routes                    list every page and its feature

Run and ship
  start                     run the hub and this app's router
  ship                      put the last commit in front of users
  ship --despite <reason>   ship when an outage means nobody can tell if it works
  ship --unchecked <reason> ship without asking GitHub. The reason is on the Runs page
  ready                     show whether new is healthy enough to become old
  build                     only build the image

Fix
  pin <feature> <reason>    send a feature to the old version
  unpin <feature> <reason>  send it back to the new version
  use <new> <old>           switch copies by hand, like 8a1baf1d02c3@3003

Look
  versions                  which copy is new and which is old
  pins                      what's on the old version
  changed <old> [new]       which features changed between two commits
  lane [base]               how much testing your last commit needs
  visit <port>              open every page on one running copy, like 3001

Less common: key, map, status, deploy, fingerprint
To name another app, put it after the command: theseus pins deepvisor
The dashboard is at http://localhost:7070`
