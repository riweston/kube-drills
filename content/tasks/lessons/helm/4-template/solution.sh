helm template preview cka/webapp --version 0.2.0 -n lesson-helm --set replicaCount=3 > {{.dir}}/preview.yaml
