# Hyperledger Fabric in healthcare: supporting material for the master's thesis

This repository is a public snapshot of the operational guides, configuration files and automation code produced
during the second use case of the master's thesis on permissioned blockchain for healthcare.
The thesis refers to it under the tag `thesis-v1.0`.

## Contents

| Folder | Thesis reference | Description |
|---|---|---|
| `operational-guides/` | Table "Second use case: operational guides produced" | Markdown guides to boot a Hyperledger Fabric network from scratch (CAs, channel configuration, CouchDB, orderers, peers, channel creation), with the configuration files they use. |
| `kubernetes/` | Kubernetes study (activity D6) | Notes on Kubernetes concepts (pods, deployments, services, ingress, DNS, storage, jobs, ...). |
| `kubernetes/practical/` | On-premise Kubernetes deployment | Practical cluster setup (kubeadm, Calico, MetalLB), the on-premise Fabric deployment (`hlf-premise`) and the block explorer. |
| `kubernetes/practical/automation-creation/` | Sidecar-based automation | Sidecar containers, GraphQL control plane, multi-client and admin web UI prototype used to automate network booting. |

## What was removed for publication

This snapshot was created from private working repositories, without their git history. For security reasons:

- **All cryptographic material was removed**: private keys, MSP/TLS directories, certificates, CA databases and genesis/channel blocks.
  Generate your own with `fabric-ca-server` / `fabric-ca-client` by following the guides.
- **Credentials were replaced by the placeholder `<PASSWORD>`**. Replace it with your own value before running a command (in a shell, `<` and `>` are redirection operators, so the placeholder must be substituted).
- **Real hostnames were anonymised** as `machine-1`, `machine-2` and `machine-3`, consistent with the thesis figures.
- Binaries (Fabric executables), `node_modules`, `vendor` directories, build output, test fixtures and screenshots containing
  credentials or network captures were removed.

As a result, the guides and configuration files document the procedure but are not a ready-to-run copy of the original environment.
