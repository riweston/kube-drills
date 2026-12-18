k -n lesson-config create secret generic db-creds --from-literal=PASSWORD=s3cr3t
k -n lesson-config patch deploy app --type=json -p '[{"op":"add","path":"/spec/template/spec/containers/0/env/-","value":
  {"name":"DB_PASSWORD","valueFrom":{"secretKeyRef":{"name":"db-creds","key":"PASSWORD"}}}}]'
k -n lesson-config rollout status deploy app
