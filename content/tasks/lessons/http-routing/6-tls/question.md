TLS Secret `web-tls` (for `app.cka.local`) exists in `lesson-http`.

Add a second listener to `web-gw`: name `https`, port `443`, protocol `HTTPS`, hostname `app.cka.local`,
terminating TLS with Secret `web-tls`. Keep the `http` listener.

`web-route` attaches to the whole Gateway, so it now serves both.
