Without a provisioner, an admin creates volumes up front and claims pick from them. In this lesson
you'll take one volume through its whole life.

Create PersistentVolume `pv-logs`: capacity `1Gi`, access mode `ReadWriteOnce`, hostPath `/srv/pv-logs`,
storageClassName `manual`, reclaim policy `Retain`.

`manual` isn't a real StorageClass. It's just a label that claims have to match.
