- Compare the rule with `k api-resources | grep -w pods`: the APIVERSION column shows the group.
- `v1` means the core group, written `""` in a rule. `apps/v1` means `apps`.
- RBAC doesn't check that a group and resource go together, so a rule like this is accepted and
  silently matches nothing.
