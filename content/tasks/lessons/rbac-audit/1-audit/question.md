Exam questions often ask what an account *may* do rather than asking you to grant it. In this lesson
you'll audit, fix and extend access in Namespace `lesson-access`, then read a kubeconfig.

ServiceAccount `reporter` in `lesson-access` already has some access.

1. Write the verbs `reporter` may use on Secrets in `lesson-access` to `{{.dir}}/secret-verbs`, one per
   line. Consider `get`, `list`, `watch`, `create`, `update` and `delete`.
2. Write `yes` or `no` to `{{.dir}}/default-secrets`: may `reporter` list Secrets in Namespace `default`?
