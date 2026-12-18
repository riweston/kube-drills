1. Install the CRD defined in `{{.dir}}/crd.yaml`.
2. Create Database `orders` in Namespace `m1-crd` with engine `postgres` and size `10Gi`.
3. Write the number of CRDs that belong to Calico (API group `crd.projectcalico.org`) to
   `{{.dir}}/calico-crd-count`.
4. Write the short name of the Database resource to `{{.dir}}/shortname`.
