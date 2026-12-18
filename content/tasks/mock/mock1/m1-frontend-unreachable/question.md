Pods anywhere in the cluster should get the nginx page from `http://frontend.m1-shop`, but they don't.

Find the cause and fix it. Keep NetworkPolicy `default-deny` in place. If you need to allow
traffic, create NetworkPolicy `allow-frontend` that lets any Pod reach the frontend Pods on port 80.
