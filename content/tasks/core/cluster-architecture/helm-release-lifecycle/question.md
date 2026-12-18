A Helm chart repository is served at `http://localhost:8879`. It has a chart called `webapp`.
Release `legacy` in Namespace `{{.ns}}` was upgraded to a broken image.

1. Add the repository as `cka`.
2. Install release `web` in Namespace `{{.ns}}` from chart `cka/webapp` **version 0.1.0**, with
   `replicaCount=2` and `service.type=NodePort`.
3. Upgrade `web` to chart **version 0.2.0**, keeping those values.
4. Roll `legacy` back to revision 1.
