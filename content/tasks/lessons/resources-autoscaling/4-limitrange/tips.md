- There's no `k create limitrange`. Copy the example from the docs page **Configure Default Memory
  Requests and Limits for a Namespace**.
- `defaultRequest` is the request, `default` is the limit.
- Defaults are filled in when a Pod is created. Pods that already exist (like `api`'s) keep what they had.
