- **Generate the rules:** `k create role x --verb=get,list --resource=pods $do`, `k create role x --verb=get --resource=pods/log $do`, and
  `k create role x --verb=get,patch --resource=deployments.apps/scale $do`. Copy the rules.
- **Edit:** `k -n lesson-access edit role deployer` and paste them under `rules`.
