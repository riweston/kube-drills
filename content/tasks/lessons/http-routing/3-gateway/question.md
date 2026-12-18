The Gateway API is Ingress's successor. It splits the job in two: a **Gateway** says where traffic
comes in, and **routes** say where it goes. GatewayClass `cka` exists.

Create Gateway `web-gw` in `lesson-http` with class `cka` and one listener named `http` on port `80`,
protocol `HTTP`.
