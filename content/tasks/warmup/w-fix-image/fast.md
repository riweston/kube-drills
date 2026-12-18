- **Why isn't it ready?** `k -n wu-broken describe pod <name>`. Read the Events at the bottom first.
- **Fix in place.** `k set image -h` has the example, but you need the container name, so get it first: `k -n wu-broken get deploy shop -o wide`.
  Then `k -n wu-broken set image deploy/shop <container>={{.IMG_NGINX}}`.
- **Check:** `k -n wu-broken rollout status deploy shop`
