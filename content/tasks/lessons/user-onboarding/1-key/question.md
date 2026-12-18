Kubernetes has no user accounts. A user is whoever presents a client certificate the cluster's CA
signed, and the certificate's CN is the username. In this lesson you'll onboard user `sam`.

Work in `/opt/course/lesson-users/` for the whole lesson.

1. Generate a 2048-bit RSA private key `/opt/course/lesson-users/sam.key`.
2. Generate a certificate signing request `/opt/course/lesson-users/sam.csr` from it with subject `/CN=sam`.
