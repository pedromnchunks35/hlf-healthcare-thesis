# Runtime Class
- Feature from kubernetes v1.20[stable]
- This page describes the RuntimeClass resource and runtime selection mechanism
- RuntimeClass is a feature for selecting the container runtime config
- The container runtime config is used to run a Pod's containers
## Motivation
- You can set a different RuntimeClass between different Pods to provide a balance of performance versus security
- Example
  - If part of your workload deserves a high level of information security assurance, you might choose to schedule those Pods so that they run in a container runtime that uses hardware virtualization
  - This way you would benefit from the extra isolation of the alternative runtime,at the expense of some additional overhead
  - You can also use RuntimeClass to run different Pods with the same container runtime but with different settings
## Setup
1. Config CRI implementation on nodes (runtime dependent)
   - The configs available through RuntimeClass are Container Runtime Interface (CRI) implementation dependent
   - Note
     - RuntimeClass assumes homogeneous node config across the cluster by default
     - To support heterogeneous node configs, see Scheduling
   - The config have a corresponding <u>handler</u> name, referenced by RuntimeClass. The handler must be a valid DNS label name
2. Create the corresponding RuntimeClass resources
    - The configs setup in setup 1 should each have an associated <u>handler</u> name, which identifies the config
    - For each handler, create a corresponding RuntimeClass object
    - The RuntimeClass resource currently only has 2 significant fields: the RuntimeClass name (<u>metadata.name</u>) and the handler (<u>handler</u>)
    - The object definition looks like this:
      ```
        # RuntimeClass is defined in the node.k8s.io API group
        apiVersion: node.k8s.io/v1
        kind: RuntimeClass
        metadata:
          # The name the RuntimeClass will be referenced by.
          # RuntimeClass is a non-namespaced resource.
          name: myclass 
        # The name of the corresponding CRI configuration
        handler: myconfiguration 
      ```
    - The name of a RuntimeClass object must be a valid <u>DNS subdomain name</u>
    - Note 
      - It is recommended that RuntimeClass write operations (create/update/patch/delete) be restricted to the cluster administrator
      - This is typically the default
      - We shall see <u>Authorization Overview</u> for more details
## Usage
- Once RuntimeClasses are configured for the cluster, you can specify a <u>runtimeClassName</u> in the Pod spec to use it
- Example
  ```
    apiVersion: v1
    kind: Pod
    metadata:
      name: mypod
    spec:
      runtimeClassName: myclass
      # ...
  ```
- This will instruct the kubelet to use the named RuntimeClass to run this pod
- If the named RuntimeClass does not exist, or the CRI cannot run the corresponding handler, the pod will enter the <u>Failed</u> terminal <u>phase</u>
- Look for a corresponding <u>event</u> for an error message
- If no <u>runtimeClassName</u> is specified, the default RuntimeHandler will be used, which is equivalent to the behavior when the RuntimeClass feature is disabled
## CRI config
- There is a section for CRI installation
## containerd
- Runtime handlers are configred through containerd's config at <u>/etc/containerd/config.toml</u>
- Valid handlers are configured under the runtimes section:
  ```
    [plugins."io.containerd.grpc.v1.cri".containerd.runtimes.${HANDLER_NAME}]
  ```
## CRI-O
- Runtime handlers are configured through CRI-O's config at <u>/etc/crio/crio.conf</u> 
- Valid handlers are configured under the <u>crio.runtime table</u>
  ```
   [crio.runtime.runtimes.${HANDLER_NAME}]
    runtime_path = "${PATH_TO_BINARY}"
  ```
- There is a doc respecting that
## Scheduling
- Feature from kubernetes v1.16[beta]
- By specifying the <u>scheduling</u> field for a RuntimeClass, you can set constraints to ensure that Pods running with this RuntimeClass are scheduled to nodes that support it
- If <u>Scheduling</u> is not set, the RuntimeClass is assumed to be supported by all nodes
- To ensure pods land on nodes supporting a specific RuntimeClass, that set of nodes should have a common label which is then selected by the <u>runtimeclass.scheduling.nodeSelector</u> field
- The RuntimeClass's nodeSelector is merged with the pod's nodeSelector in admission, effectively taking the intersection of the set of nodes selected by each
- If there is a conflict, the pod will be rejected
- If the supported nodes are tainted to prevent other RuntimeClass pods from running on the node, you can add <u>tolerations</u> to the RuntimeClass
- As with the <u>nodeSelector</u>, the tolerations are merged with the pod's tolerations in admission, effectively taking the union of the set of nodes tolerated by each
## Pod Overhead
- Feature from kubernetes v1.24[stable]
- You can specify overhead resources that are associated with running a Pod
- Declaring overhead allows the cluster (including the scheduler) to account for it when making decisions about Pods and resources
- Pod overhead is defined in RuntimeClass through the <u>overhead</u> field
- Through the use of this field, you can specify the overhead of running pods utilizing this RuntimeClass and ensure there overheads are accounted for in kubernetes