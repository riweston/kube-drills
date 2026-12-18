`deny-all` cut `db` off from everyone, `backend` included.

Create NetworkPolicy `allow-to-db` so that `db` accepts TCP 80 from Pods labelled `app=backend`.
