Helm installs a **chart** (a templated app) as a **release**, and keeps a history of every change to
it. A chart repository is served at `http://localhost:8879`. In this lesson you'll take one release
through its whole life.

1. Add the repository as `cka`.
2. Install release `web` in Namespace `lesson-helm` from chart `cka/webapp` **version 0.1.0**, with `replicaCount=2`.
