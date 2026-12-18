ServiceAccount `cleaner` deletes stuck Pods in `lesson-access`, but gets `Forbidden`. Its RoleBinding is
fine.

Fix Role `cleaner` so `cleaner` can get, list and delete Pods there, and nothing more.
