- No `k create pv` either. Search the docs for **Configure a Pod to Use a PersistentVolume**: its
  hostPath PV is almost exactly this.
- PVs are cluster-wide: no Namespace.
- `k get pv` shows STATUS `Available` until a claim binds it.
