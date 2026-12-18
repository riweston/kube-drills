A regular sidecar has two problems: it may start after the app, and it keeps a Job's Pod from finishing.
A **native sidecar** is an init container that keeps running, so it starts before the app and stops after it.

Turn `ticker` into a native sidecar: move it from `containers` to `initContainers`, after `setup`, with
`restartPolicy: Always`.
