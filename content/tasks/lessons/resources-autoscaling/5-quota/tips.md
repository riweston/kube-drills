- `k create quota -h` takes `--hard=key=value,...`.
- `k describe quota` shows **Used** next to **Hard**. Here: `api`'s 100m plus `scratch`'s 50m.
- Once a quota limits `requests.cpu`, every new Pod must set a CPU request. The LimitRange from the last
  step fills one in, so nothing breaks.
