`kubectl edit` won't change a static Pod: the mirror Pod is read-only. The file on the node is the
source of truth.

Give `web-static` the label `tier=static` and a CPU request of `10m`.
