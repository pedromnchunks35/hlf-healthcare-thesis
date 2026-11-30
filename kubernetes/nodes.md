# Nodes
- Kubernetes runs your workload by placing containers into Pods to run on Nodes
- A node may be a virtual or physical machine, depending on the cluster
- Each node is managed by the control plane and contains the services necessary to run Pods
- Typically you have several nodes in a cluster
- In a learning or resource-limited environment, you might have only one node
- The components on a node include kubelet, a container runtime and the kube-proxy
## Management
- There are two ways to have Nodes added to the API server
  1. The kubelet on a node self-register to the control plane
  2. You (or another human user) manually add a node object
- After you create a Node object or the kubelet on a node self-registers, the control plane checks whether the new node object is valid
- Example
  - In case of this manifest
    ```
        {
          "kind": "Node",
          "apiVersion": "v1",
          "metadata": {
            "name": "10.240.79.157",
            "labels": {
              "name": "my-first-k8s-node"
            }
          }
        }
    ```
    - Kubernetes creates a Node object internally (the representation)
    - Kubernetes checks that a kubelet has registered to the api server that matches <u>metadata.name</u> field of the Node
    - If the node is healthy (all necessary services are running), then it is eligible to run a Pod
    - Otherwise, that node is ignored for any cluster activity until it becomes healthy
## Node name uniqueness
- The <u>name</u> identifies a Node
- Two nodes cannot have the same name at the same time
- Kubernetes also assumes that a resource with the same name is the same object
- In case of a node, it is implicitly assumed that an instance using the same name will have the same state (ex: network settings,root disk contents) and attributes like node labels
- This may lead to inconsistencies if an instance was modified without changing its name
- If the Node needs to be replaced or updated significantly, the existing Node object needs to be removed from API server first and re-added after the update
## Self-registration of Nodes
- When the kubelet flag <u>--register-node</u> is true (default), the kubelet will attempt to register itself with the API server. This is the preffered pattern, used by most distros
- For self-registration, the kublet is tarted with the following options:
  - <u>--kubeconfig</u>
    - Path to credentials to authenticate itself to the API server
  - <u>--cloud-provider</u>
    - How to talk to a cloud provider to read metadata about itself
  - <u>--register-node</u>
    - Automatically register with the API server
  - <u>--register-with-taints</u>
    - Register the node with the given list of taints (comma separed $<key>=<value>:<effect>$)
  - <u>--node-ip</u>
    - Optional comma-separated list of the IP addresses for the node
    - You can only specify a single address for each address family
    - Example
        - in a single-stack IPv4 cluster, you set this value to be the IPv4 address that the kublet should use for the node
        - there are infos about running a dual stack
    - In case we dont specify this, the kubelet uses the nodes default IPv4 address, if any
    - If the node has no IPv4 addresses then the kubelet uses the nodes default IPv6 address
  - <u>--node-labels</u>
    - Labels to add when registering the node in the cluster
  - <u>--node-status-update-frequency</u>
    - Specifies how often kubelet posts its node status to the API server
- When the <u>Node authorization mode</u> and <u>NodeRestriction admission</u> are enabled, kubelets are only authorized to create/modify their own Node resource
- Note
  - As mentioned in the <u>Node name uniqueness</u> section
  - When node config needs to be updated, it is a good practise to re-register the node with the API server
  - FOr example, if the kubelet being restarted with the new set of <u>--node-labels</u>,but the same Node name is used, the change will not take an effect, as labels are being set on the Node registration
  - Pods already scheduled on the node may misbehave or cause issues if the Node configuration will be changed on kubelet restart
  - For example, already running Pod may be tainted against the new labels assigned to the node, while other POds, that are incompatible with that Pod will be scheduled based on this new label
  - Node registration ensures all Pods will be drained and properly scheduled
## Manual Node administration
- You can create and modify objects using kubectl
- When you want to create objects manually, set the kubelet flab <u>--register-node=false</u>
- You can modify Node objects regardless of the setting of <u>--register-node</u>
  - example
    - You can set labels on an existing Node or mark it unschedulable
- You can use labels on Nodes in conjunction with node selectors on Pods to control scheduling
  - example
    - You can constrain a Pod to only be eligible to run on a subset of the available nodes
- Marking a node as unshedulable prevents the scheduler from placing new pods onto that Node but does not affect existing Pods on the Node
- This is useful as a preparatory step before a node reboot or other maintenance
- To mark a Node unschedulable, run:
  ```
    kubectl cordon $NODENAME
  ```
- See <u>Safely Drain a Node</u> for more details
- Note
  - Pods that are part of DaemonSet tolerate being run on a unschedulable Node
  - DaemonSets typically provide node-local services that should run on the Node even if it is being drained of workload apps
## Node Status
- The node status contains the following info:
  - Addresses
  - Conditions
  - Capacity and Allocatable
  - Info
- We can use <u>kubectl</u> to view Node's status and other details:
  ```
    kubectl describe node (NAME OF THE NODE HERE)
  ```
## Node hearthbeats
- Heartbeats, sent by kubernetes nodes, help your cluster determine the availability of each node, and to take action when failures are detected
- For nodes there are two forms of heartbeats_
  - Updates to the <u>.status</u> of a Node
  - <u>Lease</u> objects within the <u>kube-node-lease</u> namespace
## Node Controller
- The node controller is a kubernetes control plane component that manages various aspects of nodes
- The node controller has multiple roles in a node's life
- The first is assigning a CIDR block to the node when it is registered (if CIDR assignment is turned on)
- The second is keeping the node controller's internal list of nodes up to date with the cloud providers list of available machines
- When running in a cloud environment and whenever a node is unhealthy, the node controller asks the cloud provider if the VM for that node is still available
- If not, the node controller deletes the node from its list of nodes
- The third is monitoring the node's health. The node controller is responsible for:
  - In the case that a node becomes unreachable, updating the <u>Ready</u> condition in the Node's <u>.status</u> field- In this case the node controller sets the <u>Ready</u> to <u>unknown</u> and submitting the first eviction request
## Rate limits on eviction
- In most cases, the node controller limits the eviction rate to <u>--node-eviction-rate</u> (default 0.1) per second
- This means it wont evict pods from more than 1 node per 10 seconds
- The node eviction behavior changes when a node is given availability zone becomes unhealthy
- The node controller checks what percentage of nodes in the zone are unhealthy (the <u>Ready</u> condition is <u>Unknown</u> or <u>False</u>) at the same time:
  - If the fraction of unhealthy nodes is at least <u>--unhealthy-zone-threshold</u>(default 0.55), then the eviction rate is reduced
  - If the cluster is small (ex: has less than or equal to <u>--large-cluster-size-threshold</u> nodes -default 50), then evictions are stopped
  - Otherwise, the eviction rate is reduced to <u>--secondary-node-eviction-rate</u> (default 0.01) per second
- The reason these policies are implemented per availability zone is because one availability zone might become partitioned from the control plane while the others remain connected.
- If your cluster does not span multiple cloud provider availability zones, then the eviction mechanism does not take per-zone unavailability into account
- A key reason for spreading your nodes across availability is so that the workload can be shifted to healthy zones when one entire zones goes down
- Therefore, if all nodes in a zone are unhealthy, then the node controller evicts at the normal rate of <u>--node-eviction-rate</u>
- The corner case is when all zones are completely unhealthy(none of nodes are healthy). In such a case, the node controller assumes that there is some problem with connectivity between the control plane and the nodes and does not perform any evictions(if some nodes reapper, the node controller does evict pods from the remaining nodes that are unhealthy or unreachable)
- The node controller is also responsible for evicting pods running on nodes with <u>NoExecute</u> tains
- Unless those pods tolerate that taint
- The node controller also adds taints corresponding to node problems like node unreachable or not ready
- This means that the scheduler wont place Pods onto unhealthy nodes
## Resource capacity tracking
- Node objects track information about the Node's resource capacity (memory available,number of CPUS, etc..)
- Nodes that self register report their capacity during registration
- If you manually add a Node, then you need to set the node's capacity information when you add it
- The Kubernetes scheduler ensures that there are enough resources for all Pods on a Node
- The scheduler checks that the sum of the requests of the containers on the node is no greater than the node's capacity
- That sum of requests includes all containers managed by the kubelet
- It excludes any containers started directly by the container runtime
- It also excludes any processes running outside of the kubelets control
- Note
  - If you want explicitly reserve resources for non-Pod processes, there is a section about it
## Node topology
- Feature from kubernetes v1.18 [beta]
- If you have enabled the <u>TopologyManager</u> feature gate, then the kubelet can use topology hints when making resource assignment decisions
- There is a section about this
## Graceful node shutdown
- Feature from kubernetes v1.21 [beta]
- The kubelet attempts to detect node system shutdown and terminates pods running on the node
- Kubelet ensures that pods follow the normal <u>pod termination process</u> during the node shutdown
- During node shutdown, kubelet does not accept new Pods(even if those Pods are already bound to the node)
- The Graceful node shutdown feature depends on systemd since it takes advantage of <u>systemd inhibitor locks</u> to delay the node shutdown with a given duration
- Graceful node shutdown is controlled with the <u>GracefulNodeShutdown</u> feature gate wich is enabled by default in 1.21
- Note that by default, both configuration options described below, <u>shutdownGracePeriod</u> and <u>shutdownGracePeriodCriticalPods</u> are set to zero. This means that the graceful shutdown is not enabled
- To activate the feature, the two kubelet config settings should be configured appropriately and set to non-zero values
- Once systemd detects or notifies node shutdown, the kubelet sets a <u>NotReady</u> condition on the Node, with the <u>Reason</u> set to "node is shutting down"
- The kube-scheduler honors this conditions and does not schedule any Pods onto the affected node
- Other third-party schedulers are expected to follow the same logic
- This means that new Pods wont be scheduled onto that node and therefore none will start
- The kubelet also rejects Pods during the <u>PodAdmission</u> phase if an ongoing node shutdownhas been detected
- Even with a toleration for for <u>node.kubernetes.io/not-ready:noSchedule</u> do not start there
- At the same time when kubelet is setting that condition on its Node via the API, the kubelet also begins terminating any Pods that are running locally
- During a greceful shutdown , kubelet terminates pods in two phases:
  1. Terminate regular pods running on the node
  2. Terminate critical pods running on the node
- Graceful node shutdown feature is configured with two <u>kubeletConfiguration</u> options:
- shutdownGracePeriod
  - Specifies the total duration that the node should delay the shutdown by
  - This is the total grace period for pod termination for both regular and critical pods
- shutdownGracePeriodCritialPods
  - Specifies the duration used to terminate <u>critical pods</u> during a node shutdown
  - This value should be less than <u>shutdownGracePeriod</u>
- note
  - There are cases when Node termination was cancelled by the system (or perhaps manually by an administrator). In either of those situations the Node will return to the <u>Ready</u> state
  - However, pods which already started the process of termination will not be restored by kubelet and will need to be re-scheduled
- Example
  - if <u>shutdownGracePeriod=30s</u>, and <u>shutdownGracePeriodCriticalPods=10s</u>, kubelet will delay the node shutdown by 30 secs
  - During this shutdown, the first 20 (30-10) seconds would be reserved for gracefully terminating normal pods, and the last 10 seconds would be reserved for terminating <u>critical pods</u>
- Note
  - When pods were evicted during the graceful node shutdown, they are marked as shutdown
  - Running <u>kubectl get pods</u> show the status of the evicted pods as <u>Terminated</u>
  - And <u>kubectl describe pod</u> indicates that the pod was evicted because of node shutdown
## Pod Priority based graceful node shutdown
- Feature from kubernetes 1.24 [beta]
- For more flexibility, during graceful node shutdown around the ordering of pods during shutdown, graceful node shutdown honors the PriorityClass for Pods, provided that you enabled this feature in your cluster
- The feature allows cluster administers to explicitly define the ordering of pods during graceful node shutdown based on <u>priority classes</u>
- The <u>Graceful Node Shutdown</u> feature, as described above, shuts down pods in two phases, non-critical pods, followed by critical pods.
- If additional flexibility is needed to explicitly define the ordering of pods during shutdown in a more granular way, pod priority based graceful shutdown can be used
- When graceful node shutdown honors pod priorities, this make it possible to do graceful node shutdown in multiple phases
- Each phase shuts down a particular priority class of pods
- The kublet can be configured with the exact phases and shutdown time per phase
- Assumming the following custom pod priority classes in a cluster:
  ![Example of priority classes](../assets/pod-priority-classes-1.png)
- Within the kubelet configuration the settings for <u>shutdownGracePeriodByPodPriority</u> could look like this:
  ![Example of priority classes 2](../assets/pod-priority-classes-2.png)
- The corresponding kubelet config YAML config would be:
  ```
    shutdownGracePeriodByPodPriority:
  - priority: 100000
    shutdownGracePeriodSeconds: 10
  - priority: 10000
    shutdownGracePeriodSeconds: 180
  - priority: 1000
    shutdownGracePeriodSeconds: 120
  - priority: 0
    shutdownGracePeriodSeconds: 60
  ```
- This example implies that any pod with <u>priority</u> value >= 100000 will get just 10 secs to stop
- any pod with value >= 10000 and < 100000 will get 180 secs to stop
- any pod with value >= 1000 and < 10000 will get 120 secs to stop
- All other pods will get 60 secs to stop
- If the feature is enabled but there is no config file, then no ordering action will be taken
- Using the feature requires enabling the <u>GracefulNodeShutdownBasedOnPodPriority</u> feature gate and setting <u>shutdownGracePeriodByPodPriority</u> in the kublet config to the desired configuration containing the pod priority class values and their respective shutdown periods
- Note
  - The ability to take Pod priority into account during graceful node shutdown was introduced as a alpha feature in kubernetes v1.23. 
  - In kubernetes 1.28 the feature is beta and is enabled by default 
- Metrics <u>graceful_shutdown_start_time_seconds</u> and <u>graceful_shutdown_end_time_seconds</u> are emitted under the kubelet subsystem to monitor node shutdowns
## Non-graceful node shutdown handling
- Feature from kubernetes v1.28[stable]
- A node shutdown action may not be detected by kubelet's node shutdown Manager, either because the command does not trigger the inhibitor locks mechanism used by kubelet or because of a user error
- example
  - the ShutdownGracePeriod and ShutdownGracePeriodCriticalPods are not config properly
- When a node is shutdown but not detected by kubelets node shutdown manager, the pods that are part of a StatefulSet will be stuck in terminating status on the shutdown node and cannot move to a new running node
- This is because kubelet on StatefulSet cannot create a new pod with the same name
- If there are volumes used by the pods, the VolumeAttachments will not be deleted from the original shutdown node so the volumes used by these pods cannot be attached to a new running node
- As a result, the app running on StatefulSet cannot function properly
- If the original shutdown node comes up, the pods will be deleted by kubelet and new pods will be created on a different running node
- If the original shutdown node does not come up, these pods will be stuck in terminating status on the shutdown node forever
- To mitigate the above situation, a user can manually add the taint <u>node.kubernetes.io/out-of-service</u> with either <u>NoExecute</u> or <u>NoSchedule</u> effect to a node marking it out-of-service.
- If the <u>NodeOutOfServiceVolumeDetach</u> feature gate is enabled on <u>kube-controller-manager</u>, and a Node is marked out-of-service with this taint, the pods on the node will be forcefully deleted if there are no matching tolerations on it and volume detach operations for the pods terminating on the node will happen immediately
- This allows the Pods on the out-of-service node to recover quickly on a different node
- In a non-graceful shutdown, pods are terminated in the two phases:
  1. Force delete the Pods that do not have matching <u>out-of-service</u> tolerations
  2. Immediately perform detach volume operations for such pods
- Note
  - Before adding the taint <u>node.kubernetes.io/out-of-service</u>, it should be verified that the node is already in shutdown or power off state (not in the middle of an restart)
  - The user is required to manually remove the out-of-service taint after the pods are moved to a new node and the user has checked that the shutdown node has been recovered since the user was the one who originally added the taint
## Swap memory management
- Feature from kubernetes v1.28[beta]
- To enable swap on a node, the <u>NodeSwap</u> feature gate must be enabled on the kubelet, and the <u>--fail-to-swap-on</u> command line flag or <u>failSwapOn</u> configuration setting must be set to false
- warning 
  - When the memory swap feature is turned on
  - Kubernetes data such as the content of Secret objects that were written to tmpfs now could be swapped to disk
- A user can also optionally configure <u>memorySwap.swapBehavior</u> in order to specify how a node will use swap memory
- For example: 
  ```
    memorySwap:
      swapBehavior: UnlimitedSwap
  ```
  - UnlimitedSwap (default)
    - Kubernetes workloads can use as much swap memory as they request, up to the system limit
  - LimitedSwap
    - The utilization of swap memory by Kubernetes workloads is subject to limitations
    - Only Pods of Burstable QoS are permitted to employ swap
- If configuration for <u>memorySwap</u> is not specified and the feature gate is enabled, by default the kubelet will apply the same behavior as the <u>UnlimitedSwap</u> setting
- With <u>LimitedSwap</u>, pods that do not fall under the Burstable QoS classification (example <u>BestEffort</u>/<u>Guaranteed</u> QoS Pods) are prohibited from utilizing swap memory
- To maintain the aforementioned security and node health guarantees, these pods are not permitted to use swap memory when <u>LimitedSwap</u> is in effect
- Before detailing the calculation of the swap limit, we need to define the following terms:
  - nodeTotalMemory
    - The total amount of physical memory available on the node
  - totalPodsSwapAvailable
    - The total amount of swap memory on the node that is available for use by Pods (some swap memory may be reserved for system use)
  - containerMemoryRequest
    - The containers memory request
- Swap limitation is configured as: (containerMemoryRequest/nodeTotalMemory)*totalPodsSwap
- It is important to note that, for containers within Burstable QoS Pods, it is possible to opt-out of swap usage by specifying memory requests that are equal to memory limits 
- Containers configured in this manner will not have access to swap memory
- Swap is supported only with cgroup v2, cgroup v1 is not supported
