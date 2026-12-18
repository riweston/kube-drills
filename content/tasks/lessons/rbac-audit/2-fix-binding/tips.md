- Read both halves: `k -n lesson-access describe role deployer` and `k -n lesson-access describe rolebinding deployer`.
- A ServiceAccount subject names its Namespace. `deployer` in `default` is a different account from
  `deployer` in `lesson-access`, even if no such account exists.
- `subjects` can be edited in place. `roleRef` can't: to change it, delete and recreate the binding.
