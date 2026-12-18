Namespace `lesson-http` runs two versions of a web app behind Services `web-v1` and `web-v2` (port 80).
IngressClass `nginx` exists. No controller runs here, so you're graded on the spec.

Create Ingress `web` with class `nginx` that sends everything for host `app.cka.local` (path `/`,
pathType `Prefix`) to Service `web-v1` on port 80.
