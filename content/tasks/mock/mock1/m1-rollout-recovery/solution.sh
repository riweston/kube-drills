k -n m1-roll rollout history deploy payments
echo 3 > {{.dir}}/bad-revision
k -n m1-roll rollout undo deploy payments          # back to revision 2
k -n m1-roll patch deploy payments -p '{"spec":{"revisionHistoryLimit":5,"progressDeadlineSeconds":120}}'
k -n m1-roll rollout status deploy payments
