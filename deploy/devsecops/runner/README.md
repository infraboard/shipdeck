# DevSecOps ephemeral plugin runner (local default)

Local `docker-desktop` Kubernetes has the `shipdeck-system` namespace and running `shipdeck-agent`.
A plugin task should be created as an ephemeral `batch/v1 Job` (template: `plugin-job.example.yaml`):

- single Job per task, `restartPolicy: Never`, `ttlSecondsAfterFinished: 600`
- `automountServiceAccountToken: false`, but explicitly projected short-lived SA token
  (`audience: shipdeck`, `expirationSeconds: 600`) is mounted for the K8s OIDC -> Vault JWT route
- no hostPath / hostNetwork / privileged, read-only rootfs, non-root, drop caps
- no long-lived API token inside the image; pass `api_token` via a per-run Secret/env
- egress: template `egress.example.yaml` (default-deny + DNS; add explicit allow for server/MinIO/Vault).
  Docker Desktop's default CNI may not enforce NetworkPolicy; real egress enforcement needs kind+Calico.

These files are not auto-applied: AGENTS forbids direct `kubectl apply`; use platform job dispatch /
pipeline API to create the Job. `kubectl create --dry-run=client` is only used for schema validation.
