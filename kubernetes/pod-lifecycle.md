# Pod Lifecycle
- This page describes the lifecycle of a Pod
- Pods follow a defined lifecycle
- Starting at <u>Pending</u>,movinto through <u>Running</u> if at least one of its primaty containers starts OK, and then through either the <u>Succeeded</u> or <u>Failed</u> phases depending on whether any container in the Pod terminated in failure
- Whilst (Meanwhile) a Pod is running, the kubelet is able to restart containers to handle some kind of faults
- Within a Pod, Kubernetes tracks different container states and determines what action to take to make the Pod healthy again
- In the Kubernetes API, Pods have both a specification and an actual status
- The status for a Pod object consists of a set of Pod conditions
- You can also inject custom readiness information into the condition data for a Pod, if that is useful to your app
- Pods are only scheduled once in their lifetime
- Once a Pod is scheduled (assigned) to a Node, the Pod runs on that Node until it stops or is terminated
## Pod lifetime
- Like individual app containers, Pods are considered to be relatively ephemeral (rather than durable) entities
- Pods are created, assigned a unique ID (UID), and scheduled to nodes where they remain until termination (according to restart policy) or deletion
- If a Node dies, the Pods scheduled to that Node are scheduled for deletion after a timout period
- Pods do not, by themselves, self-heal
- If a Pod is scheduled to a node that then fails, the Pod is deleted
- Likewise, a Pod won't survive an eviction due to a lack of resources or Node maintenance
- Kubernetes uses a higher-level abstraction, called a controller, that handles the work of managing the relatively disposable Pod instances
- A given Pod (as defined by a UID) is never "rescheduled" to a different node
- Instead, that Pod can be replaced by a new, near-identical Pod, with even the same name if desired, but with a different UID
- When something is said to have the same lifetime as a Pod, such as a volume, that means that the thing exists as long as that specific Pod (with that exact UID) exists
- If the Pod is deleted for any reason, and even if an identical replacement is created, the related thing (a volume, for example) is also destroyed and created a new
![pod example diagram](../assets/pod-example-diagram.png)
## Pod Phase
- A Pod's <u>status</u> field is a PodStatus object,which has a <u>phase</u> field
- The phase of a Pod is a simple, high-level summary of where the Pod is in its lifecycle
- The phase is not intended to be a comprehensive rollup of observations of container or Pod state, nor is it intended to be a comprehensive state machine
- The number and meaning of Pod phase values are tightly guarded
- Other than what is documented here, nothing should be assumed about Pods that have a given <u>phase</u> value
- Here are the possible values for <u>phase</u>:
![phase values](../assets/phase-values.png)
- Note
  - When a Pod is being deleted, it is shown as <u>Terminating</u> by some kubectl commands
  - This <u>Terminating</u> status is not one of the Pod phases
  - A Pod is granted a term to terminate gracefully, which defaults to 30 seconds
  - You can use the flag <u>--force</u> to terminate a Pod by force
- Since Kubernetes v1.27, the kubelet transitions deleted Pods, except for static Pods and force-deleted Pods without a finalizer, to a terminal phase (<u>Failed</u> or <u>Succeeded</u> depending on the exit status of the pod containers) before their deletion from the API server
- If a node dies or is disconnected from the rest of the cluster, kubernetes applies a policy for setting the <u>phase</u> of all Pods on the lost node to Failed
## Container states
- As well as the phase of the Pod overall, kubernetes tracks the state of each container inside a Pod
- You can use container lifecycle hooks to trigger events to run at certain points in a container's lifecycle
- Once the scheduler assigns a Pod to a Node, the kubelet starts creating containers for that Pod using a container runtime
- There are three possible container states: <u>waiting</u>,<u>Running</u> and <u>Terminated</u>
- To check the state of a Pod's containers, you can use <u>kubectl describe pod $<name-of-pod>$</u>
- The output shows the state for each container within the Pod
- Container states:
  - **Waiting**
    - If a container is not in either the <u>Running</u> or <u>Terminated</u> state, it is <u>Waiting</u>
    - This means is still running operations it requires in order to complete start up
    - Example
      - Pulling the container image from a container image registry, or applying Secret Data
    - When you use <u>kubectl</u> to query a Pod with a container that is <u>Waiting</u>, you also see a Reason field to summarize why the container is in that state
  - **Running**
    - The <u>Running</u> status indicates that a container is executing without issues
    - If there was a <u>postStart</u> hook configured, it has already executed and finished
    - When you use <u>kubectl</u> to query a Pod with a container that is <u>Running</u>, you also see information about when the container entered the <u>Running</u> state
  - **Terminated**
    - A container in the <u>Terminated</u> state began execution and then either ran to completion or failed for some reason
    - When you use <u>kubectl</u> to query a Pod with a container that is <u>Terminated</u>, you see a reason, an exit code, and the start and finish time for that container's period of execution
    - In case a containe rhas a <u>preStop</u> hook configured, this hook runs before container enters the <u>Terminated</u> state
## Container restart policy
- The <u>spec</u> of a Pod has a <u>restartPolicy</u> field with possible values Always,OnFailure and Never
- The default value is Always
- The <u>restartPolicy</u> applies to all containers in the Pod
- <u>restartPolicy</u> only refers to restarts of the container by the kubelet on the same node
- After container in a Pod exit, the kubelet restarts them with a exponential back-off delay (10s,20s,40s,...) that is capped at five minutes
- Once a container has executed for 10 minutes without any problems, the kubelet resets the restart backoff timer for that container
## Pod conditions
- A Pod has a PodStatus, which has an array of <u>PodConditions</u>
- THis represents the status for where the Pod has passed or not
- Kubelet manages the following PodConditions:
  - PodScheduled
    - The pod has been scheduled to a node
  - PodReadyToStartContainers
    - Pod sandbox has been sucessfully created and networking configured
  - ContainerReady
    - All containers in the Pod are ready
  - Initialized
    - all init containers have completed sucessfully
  - Ready
    - The Pod is able to serve requests and should be added to the load balancing pools of all matching Services
  
![Pods lifecycle fields](../assets/pods-life-cycle-fields.png)

## Pod Readiness
- Feature from kubernetes v1.14 [stable]
- We can add extra feedback or signals into PodStatus: Pod readiness
- In order to enabled this, we need to specify additional conditions that the kubelet evaluates for Pod readiness by setting <u>readinessGates</u> in the Pod's <u>spec</u>
- These are selected and determined by the <u>status.condition</u> in the <u>status.conditions</u>
- If the status is not found, the condition is defaulted to "False"
- Example of the config
  ```
    kind: Pod
    ...
    spec:
      readinessGates:
        - conditionType: "www.example.com/feature-1"
    status:
      conditions:
        - type: Ready                              # a built in PodCondition
          status: "False"
          lastProbeTime: null
          lastTransitionTime: 2018-01-01T00:00:00Z
        - type: "www.example.com/feature-1"        # an extra PodCondition
          status: "False"
          lastProbeTime: null
          lastTransitionTime: 2018-01-01T00:00:00Z
      containerStatuses:
        - containerID: docker://abcd...
          ready: true
    ...
  ```
## Status for Pod readiness
- To set the <u>status.conditions</u> for the Pod, apps and operators should use <u>PATCH</u> action
- We can use <u>Kubernetes client library</u> to set custom pod conditions 
- The pod is evaluated as ready when:
  - All containers are ready
  - All conditions in <u>readinessGates</u> are <u>True</u>
- If the containers are all ready but the custom conditions are missing or <u>False</u>, the Pod's condition will be <u>ContainersReady</u>
## Pod network readiness
- Feature from kubernetes v1.25[alpha]
- This condition got renamed from PodHasNetwork to PodReadyToStartContainers
- Order of events when a Pod gets scheduled
  - It needs to be admited by the kubelet
  - It needs to have volumes mounted
  - After, the kubelet works with the container runtime to set up a runtime sandbox and configure networking for the Pod
  - In case <u>PodReadyToStartContainersCondition</u> feature gate is enabled, kubelet reports whether a pod has reached this initialization milestone through the <u>PodReadyToStartContainers</u> condition in the <u>status.conditions</u> field of a Pod
  - The <u>PodReadyToStartContainers</u> is set to <u>False</u> by the kubelet when it detects a Pod does not have a runtime sandbox with networking configured. This occurs when the following scenarios happen:
    - Early in the lifecycle of the Pod, when the kubelet has not yet begun to set up a sandbox for the Pod using the container runtime
    - Later in the lifecycle of the Pod, when the Pod sandbox has been destroyed due to either
      - The node rebooting, without the Pod getting evicted
      - For container runtimes that use virtual machines for isolation, the Pod sandbox virtual machine rebooting, which then requires creating a new sandbox and fresh container network config
- The <u>PodReadyToStartContainers</u> condition is set to <u>True</u> in case the sandbox is setted sucessfully and network config by the runtime plugin
- Kubelet can start pulling images and create containers after the <u>PodReadyToStartContainers</u> it has the value <u>True</u>
- Case the initContainers is enabled, then it is sets the condition to <u>True</u> of that same property after the sandbox success
- Case the initContainers is not true, we still can have the same property but it is setted as <u>True</u> even before the sandbox setting  
## Container probes
- Diagnostic performed periodically by <u>Kubelet</u>
- It does so by making network requests or executing code
- Check Mechanisms
  - exec
    - It executes a command inside of the container which in case of return code 0 then it was sucessfull
  - grpc
    - This probe is for grpc service verification, which should implement a helth check interface and return <u>Serving</u> in the <u>status</u>
  - httpGet
    - It performs a HTTP <u>GET</u> request against a Pod IP address 
    - It uses a specific http address and port
    - It returns sucess case the code is less that 400 (ex: 200)
  - tcpSocket
    - It makes a TCP check against the Pod IP address in a specific port
    - It gets sucessfull case the port is open
- WARNING
  - We shall be careful with <u>exec</u> because in case of a higher number of containers in a Pod, it may cause some kind of overhead
## Probe outcome 
- Each probe has one of the three results: 
  - Success
    - The container passed the diagnostic
  - Failure
    - It failed
  - Unknown
    - It failed but it will make more checks
## Type os Probe
- There are three types of probes
  - livenessProbe
    - Checks if the container is alive
    - Case it isnt, it kills him and starts a <u>restartPolicy</u>
    - Case there is no probe config for this, then it returns <u>Success</u> by default
  - readinessProbe
    - Checks if a container is ready to receive requests
    - If it fails, the ip address is removed from the services that may want to use it
    - The default state case it isnt provided is <u>Success</u>
    - The default state in the beggining is <u>Failure</u>
  - startupProbe
    - It checks if the containers have been started 
    - All other probes are disabled until this one works
    - Case it fails, the kubernetes kills the container and obligates it to start a <u>restart Policy</u>
    - Default value by omission is <u>Success</u>
## When to use..
- liveness probe
  - When your app does not crash completily
  - Either way the kubernetes handles it with a <u>restartPolicy</u>
- readiness probe
  - Use it to know when you can make requests to it
  - Use it in case you make maintainence, where if you send a request when it is in maintainence, it will not call this container due to its probe
  - You can use it if you have different versions of services and the client is trying to make the request to a unsupported version
  - In deletion of Pod, you dont need this because it already emits a <u>unready</u> state
- startup probe
  - useful when the service takes too long to initiation
## Garbadge collection pods
- Pod Garbadge Collector (PodGC), is a controller from the control plane 
- It cleans up terminated Pods when a given threshold is crossed
- It also cleans pods with the following conditions
  - Orphan pods - pods bounded to a node that no longer exists
  - Unsheduled terminating Pods
  - Terminating Pods bounded to a non-ready node which has the label <u>node.kubernetes.io/out-of-service</u>, when the <u>NodeOutOfServiceVolumeDetach</u> feature gate is enabled
