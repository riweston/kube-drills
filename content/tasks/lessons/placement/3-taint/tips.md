- `k taint node -h` shows the `key=value:Effect` form.
- `k -n lesson-sched describe pod <pending pod>`: the Events at the bottom say why it can't be
  scheduled, e.g. `untolerated taint {dedicated: fast}`.
- Only one node has `disk=ssd`, and now it's tainted, so there's nowhere left.
