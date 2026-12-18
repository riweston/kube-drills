ID=$(ssh cka-w1 sudo crictl ps --name ticker -q | head -1)
ssh cka-w1 sudo crictl inspect "$ID" | jq -r '.info.runtimeType' > {{.dir}}/runtime-type
ssh cka-w1 sudo crictl inspect "$ID" | jq -r '.info.pid' > {{.dir}}/pid
cat {{.dir}}/runtime-type {{.dir}}/pid
