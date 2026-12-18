Deployment `backend` in Namespace `lesson-svc` runs 2 httpd Pods. Their container port is named `http`.
In this lesson you'll make it reachable, first inside the cluster and then from outside.

Create ClusterIP Service `backend-svc` on port `8080` that targets the container port by its **name**, `http`.

**Done when:** a Pod in `lesson-svc` gets `It works!` from `http://backend-svc:8080`.
