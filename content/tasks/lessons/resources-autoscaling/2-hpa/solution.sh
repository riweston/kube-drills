k -n lesson-resources autoscale deploy api --min=1 --max=4 --cpu-percent=60
k -n lesson-resources get hpa api
