helm -n lesson-helm get values web
helm -n lesson-helm upgrade web cka/webapp --version 0.2.0 --reuse-values --set service.type=NodePort
