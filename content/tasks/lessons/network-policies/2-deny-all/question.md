Allowing by exception is safer when the default is "no".

Create NetworkPolicy `deny-all` in `lesson-np` that denies all ingress to **every** Pod in the Namespace.

`frontend` can still reach `backend`: policies add up, and your first one still allows that.
