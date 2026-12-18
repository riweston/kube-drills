`local-path` deletes a volume as soon as its claim is deleted. For data you care about, keep it.

Create StorageClass `bulk` with provisioner `rancher.io/local-path`, reclaimPolicy `Retain` and
volumeBindingMode `WaitForFirstConsumer`.
