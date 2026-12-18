When load drops for a moment, `api` shouldn't lose its replicas straight away.

Change HPA `api` so it waits **120 seconds** before scaling down: set its scale-down stabilization window.
Keep everything else.
