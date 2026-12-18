In step 5 a bad update cost you a ready replica. It shouldn't cost any.

Set `web`'s rolling update strategy to `maxSurge=1` and `maxUnavailable=0`.
