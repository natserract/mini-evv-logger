# Mini EVV Logger

Mini EVV Logger – Caregiver Shift Track

## Assumptions
### Schedule Occurrences
- A **missed schedule** is an occurrence with status = 'pending' where the occurrence_start is in the past (before the current timestamp) and has not been completed or cancelled.
- An **upcoming today schedule** is an occurrence with status = 'pending' scheduled to start later today (after the current timestamp but within the same day).
- A **today completed schedule** is an occurrence with status = 'completed' that started today.

## Next Steps
- [x] Concurrent Safe (using row-level lock - to prevent race conditions for updates to the same task row.)
- [ ] Periodic Task Scheduler (see [RFC document](https://docs.google.com/document/d/1muPkZXInqynN8KPnLXN2jlxGzgXtOfvFW5Q1SDSHQo0/edit?usp=sharing))
