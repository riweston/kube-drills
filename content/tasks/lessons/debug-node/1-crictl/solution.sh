ssh cka-w1 sudo crictl ps --name ticker
ID=$(ssh cka-w1 sudo crictl ps --name ticker -q | head -1)
echo "$ID" > {{.dir}}/container-id
ssh cka-w1 sudo crictl logs "$ID" > {{.dir}}/logs 2>&1
