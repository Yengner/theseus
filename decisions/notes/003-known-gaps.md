# Known gaps

- If the agent crashes after a rollback but before reporting it, the bad
  version is tried once more. Fix: save the result to disk first.
  Do this before running anything real.