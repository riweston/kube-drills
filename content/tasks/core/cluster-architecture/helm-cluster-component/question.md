The platform team wants a per-node agent installed with Helm: chart `node-agent` **version 1.0.0**
from the repository at `http://localhost:8879`.

The platform team already manages the chart's CRD, `agentpolicies.agents.cka.io`, with GitOps.
Your release must **not** install or take over that CRD. The chart has a value for this.

1. Add the repository as `cka`.
2. Without installing anything, write every manifest the release would create to
   `{{.dir}}/agent.yaml`. Use release name `agent`, Namespace `{{.ns}}`, and CRDs disabled.
3. Install release `agent` into Namespace `{{.ns}}` (create the Namespace) with CRDs disabled.

**Done when:** the agent runs on **every** node, the control plane included.
