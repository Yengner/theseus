# 008: Rename the project to Theseus

**Status:** Accepted

## The situation
The project was called Mini Apollo.

## What I chose
Rename it to Theseus, including the module, command, config file,
state folder, database, header, environment variable and Docker names.

## Why
The Ship of Theseus swaps its parts one at a time, and this tool does
that to a running app.

## The downside
- Containers labeled `mini.*` are no longer recognized.
- Anything that uses the old names has to be updated.
