Now that `api` requests CPU, it can scale on CPU use.

Create HorizontalPodAutoscaler `api` for Deployment `api` with min **1** and max **4** replicas, scaling on
a target average CPU utilisation of **60%**.
