# Clavis
Key-Value Database 

## Statistics

`STATS` returns current item and logical byte counts plus cumulative hits, misses, expirations, evictions, and capacity rejections.

## Snapshots

`persistence.Save` atomically writes a checksummed `.clv` snapshot from `store.Snapshot()`. `persistence.Load` validates and reads it; `store.Restore` atomically replaces Store state after discarding expired entries. Snapshot scheduling and startup restore are not wired into the server yet.
