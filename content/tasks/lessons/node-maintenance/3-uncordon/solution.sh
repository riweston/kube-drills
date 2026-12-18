k uncordon cka-w2
k -n lesson-nodes rollout restart deploy web
k -n lesson-nodes rollout status deploy web
k -n lesson-nodes get pod -o wide
