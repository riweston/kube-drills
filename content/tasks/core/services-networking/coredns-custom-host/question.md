1. Write the current CoreDNS Corefile (just its content) to `{{.dir}}/Corefile.bak`.
2. Configure CoreDNS so that `{{.host}}.cka.internal` resolves to `{{.ip}}` for every Pod
   in the cluster. Normal cluster DNS must keep working.
3. Write the ClusterIP of the cluster DNS Service to `{{.dir}}/dns-ip`.
