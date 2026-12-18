Do what you did with the Ingress, the Gateway API way.

Add a rule to `web-route` that sends path prefix `/v2` to Service `web-v2` on port 80. Everything
else still goes to `web-v1`.
