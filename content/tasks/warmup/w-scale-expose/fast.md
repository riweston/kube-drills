- **Two commands, both in `-h` examples:**
  `k -n wu-api scale deploy api --replicas=3`
  `k -n wu-api expose deploy api --port=80`
- `expose` copies the Deployment's selector for you. That's why it beats `create service`, which makes its own selector.
- **Check:** `k -n wu-api get endpointslices` should show 3 addresses.
