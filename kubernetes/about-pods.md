# Pods
- Pods are the smallest deployable units of computing that you can create and manage in kubernetes
- A pod (vagem de ervilhas) is a group of one or more containers, with shared storage and network resources and a specification for how to run the containers
- A Pod's contents are always co-located and co-scheduled and run in a shared context
- A Pod models an app-specific "logical host": it contains one or more app containers which are relatively tightly coupled
- In non-cloud contexts, apps executed on the same physical or virtual machine are analogous to cloud apps executed on the same logical host
- As well as app containers, a Pod can contain init containers that run during Pod startup
- You can also inject ephemeral containers for debugging if your cluster offers this
## What is a Pod?
- Note
  - You need to install a container runtime into each node in the cluster so that Pods can run there
- The shared context of a Pod is a set of Linux namespaces,cgroups,and potentially other facets of isolation - the same things that isolate a container
- Within a Pod's context, the individual apps may have further sub-isolations applied
- A Pod is similar to a set of containers with shared namespaces and shared filesystem volumes
## Using Pods
- The following is an example of a Pod which consists of a container running the image <u>nginx:1.14.2</u>
  ```
    apiVersion: v1
    kind: Pod
    metadata:
      name: nginx
    spec:
      containers:
      - name: nginx
        image: nginx:1.14.2
        ports:
        - containerPort: 80
  ```
- To create the pod use the following command: kubectl apply -f https://k8s.io/examples/pods/simple-pod.yaml
- Pods are generally not created directly and are created using workload resources
- See working with Pods for more info on how Pods are used with workload resources
## Workload resources for managing pods
- Usually you dont need to create Pods directly, even singleton POds
- Instead, create them using workload resources such as <u>Deployment</u> or <u>Job</u>
- If your Pods need track state, use the StatefulSet resource
- Pods in a Kubernetes cluster are used in two main ways
  - **Pods that run a sinle container**
    - The "one-container-per-pod" model is the most common kubernetes use case
    - In this case, you can think of a Pod as a wrapper around a single container
    - Kubernetes manages Pods rather than managing the containers directly
  - **Pods that run multiple containers that need to work together**
    - A pod can encapsulate an app composed of multiple co-located containers that are tightly coupled and need to share resources
    - These co-located containers form a single cohesive unit of service
      - Example
        - One container serving data stored in a shared volume to the public, while a separate sidecar container refreshes or updates those files
        - The Pod wraps these containers, storage resources, and an ephemeral network identity together as a single unit
    - Note
      - Grouping multiple co-located and co-managed containers in a single Pod is a relatively advanced use case
      - You should use this pattern only in specific instances in which your containers are tighly coupled
- Each Pod is meant to run a single instance of a given app
- If you want to scale your app horizontally (to provide more overall resources by running more instances) your should use multiple Pods, one for each instance
- In Kubernetes, this is typically referred to as replication
- Replicated Pods are usually created and managed as a group by a workload resource and its controller
- There is a section called **Pods and controllers** that uses workload resources, and their controllers, to implement scaling and auto-healing
## How Pods Manage Multiple Containers
- Pods are designed to support multiple cooperating processes (as containers) that form a cohesive unit of service
- The containers in a Pod are automatically co-located and co-scheduled on the same physical or virtual machine in the cluster
- The containers can share resources and dependencies, communicate with one another, and coordinate when and how they are terminated
- Example
  - You might have a container that acts as a web server for files in a shared volume, and a separate "sidecar" container that updates those files from a remote source, as in the following diagram:
  ![example side car pod](../assets/example-sidecar-container.png)
- Some Pods have init containers as well as app containers
- By defaut, init containers run and complete before the app containers are started
- This is a feature from kubernetes v1.28[alpha]
- Enabling the <u>SidecarContainers</u> feature allows you to specify <u>restartPolicy: always</u> for init containers
- Setting the <u>Always</u> restart policy ensures that the init containers where you set it are kept running during the entire lifetime of the Pod
- See Sidecar containers and restartPolicy for more details
- Pods natively provide two kinds of shared resources for their constituent containers: networking and storage
## Working with Pods
- You'll rarely create individual Pods directly in Kubernetes - even singleton Pods
- This is because Pods are designed as relatively ephemeral, disposable entities
- When a Pod gets created (directly by you, or indirectly by a controller), the new Pod is scheduled to run on a Node in your Cluster
- The Pod remains on that node until the Pod finishes execution, the Pod object is deleted, the Pod is evicted for lack of resources, or the node fails
- Note
  - Restarting a container in a Pod should not be confused with restarting a Pod
  - A Pod is not a process, but an environment for running container(s)
  - A Pod persists until it is deleted
- The name of a Pod must be a valid <u>DNS subdomain</u> value, but this can produce unexpected results for the Pod hostname
- For best compatibility, the name should follow the more restrictive rules for a <u>DNS label</u>
## Pod OS
- Feature from kubernetes v1.25[stable]
- You should set the <u>.spec.os.name</u> field to either <u>windows</u> or <u>linux</u> to indicate the OS on which you want the pod to run
- These two are the only operating systems supported by kubernetes
- In kubernetes v1.28, setting this field has no effect what so ever
- It only serves as metadata or confirmation because the Pod will refuse to use other operative system than the supplied by the cluster
## Pods and Controllers
- You can use workload resources to create and manage multiple Pods for you
- A controller for the resource handles replication and rollout and automatic healing in case of Pod failure
- For example, if a Node fails, a controller notices that Pods on that Node have stopped working and create a replacement Pod
- The scheduler places the replacement Pod onto a healthy Node
- Example of workload resources that manage one or more Pods
  - Deployment
  - StatefulSet
  - DaemonSet
## Pod templates
- Controllers for <u>workload</u> resources create Pods from a pod template and manage those Pods on your behalf
- PodTemplates are specifications for creating Pods, and are included in workload resources such as Deployments,Jobs, and DaemonSets
- Each controller for a workload resource uses the <u>PodTemplate</u> inside the workload object to make actual Pods
- The <u>PodTemplate</u> is part of the desired state of whatever workload resource you used to run your app
- The sample below is a manifest for a simple Job with a <u>template</u> that starts one container
- The container in that Pod prints a message then pauses
  ```
    apiVersion: batch/v1
    kind: Job
    metadata:
      name: hello
    spec:
      template:
        # This is the pod template
        spec:
          containers:
          - name: hello
            image: busybox:1.28
            command: ['sh', '-c', 'echo "Hello, Kubernetes!" && sleep 3600']
          restartPolicy: OnFailure
        # The pod template ends here
  ```
- Modifying the pod template or switching to a new pod template has no direct effect on Pods that already exist
- If you change the pod template for a workload resource, that resource needs to create replacement Pods that use the updated template
- Example
  - The StatefulSet controller ensures that running Pods match the current pod template for each StatefulSet object
  - If you edit the StatefulSet to change its pod template
  - StatefulSet starts to create new Pods based on the updated template
  - Eventually, all of the old Pods are replaced with new Pods, and the update is complete
- Each workload resource implements its own rules for handling changes to the Pod template
- If you want to read more about StatefulSet specifically, there is a tutorial called **Update strategy** in the StatefulSet basics tutorial
- On Nodes, the kubelet does not directly observe or manage any of the details around pod templates and updates
- Those details are abstracted away
- That abstraction and separation of concerns simplifies system semantics, makes it feasible to extend the cluster's behavior without changing existing code
## Pod update and replacement
- As mentioned in the previous section, when the Pod template for a workload resource is changed, the controller creates new Pods based on the updated template instead of updating or patching the existing pods
- Kubernetes does not prevent you from managing Pods directly
- It is possible to update some fields of a running Pod, in place
- However, Pod update ops like <u>patch</u> and <u>replace</u> have some limitations:
  - Most of the metadata about Pod is immutable
  - Example
    - You cannot change the <u>namespace</u>,<u>name</u>,<u>uuid</u> or <u>creationTimestamp</u> fields
    - The <u>generation</u> field is unique
    - It only accepts updates that increment the field's current value
    - If the <u>metadata.deletionTimestamp</u> is set, no new entry can be added to the <u>metadata.finalizers</u> list
    - Pod updates may not change fields other than <u>spec.containers[$*$].image</u> , <u>spec.initContainers[$*$].image</u>, <u>spec.activeDeadLineSeconds</u> or <u>spec.tolerations</u>
    - For <u>spec.tolerations</u>, you can only add new entries
    - When updating the <u>spec.activeDeadlineSeconds</u> field, two types of updates are allowed:
        - 1. setting the unassigned field to a positive number
        - 2. updating the field from a positive number to a smaller, non-negative number
## Resource sharing and communication
- Pods enable data sharing and communication among their constituent containers
- Storage in Pods
  - A Pod can specify a set of shared storage volumes
  - All containers in the Pod can access the shared volumes, allowing those containers to share data
  - Volumes also allow persistent data in a Pod to survive in case one of the containers within needs to be restarted
  - There is a section called <u>storage</u> that gives more info about how kubernetes implements shared storage and makes it available to Pods
- Pod Networking
  - Each Pod is assigned a unique IP address for each address family
  - Every container in a Pod shares the network namespace, including the IP address and network ports
  - Inside a Pod (and only then), the containers that belong to the Pod can communicate with one another using <u>localhost</u>
  - When containers in a Pod communicate with entities outside the Pod, they must coordinate how they use the shared network resources (such as ports) 
  - Within a Pod, containers share an Ip address and port space, and can find each other via localhost
  - The containers in a Pod can also communicate with each other using standard inter-process communications like SystemV semaphores or POSIX shared memory
  - Containers in different Pods have distinct IP addresses and can not communicate by OS-level IPC without special config
  - Containers that want to interact with a container running in a different Pod can use IP networking to communicate
  - Containers within the Pod see the system hostname as being the same as the configured <u>name</u> for the Pod
  - Theres more about this in the networking section
## Privileged mode for containers
- Note
  - Your container runtime must support the concept of a privileged container for this setting to be relevant
- Any container in a pod can run in privileged mode to use operating system administrative capabilities that would otherwise be inacessible
- This is available for both Windows and Linux
- Linux Privileged Containers
  - In Linux, any container in a Pod can enable privileged mode using the <u>privileged</u> linux flag on the security context of the container spec
  - Is is useful for container that want to use operating system administrative capabilities such as manipulating the network stack of acessing hardware devices
- Static Pods
  - Static Pods are managed directly by the kubelet daemon on a specific node, without the API server observing them
  - Whereas most Pods are managed by the control plane (for example, a Deployment), for static Pods, the kubelet directly supervises each static Pod (and restarts it if it fails)
  - Static Pods are always bound to one kubelet on a specific node
  - The main use for static Pods is to run self-hosted control plane
  - This means, the kubelet to supervise the individual control plane components
  - The kubelet automatically tries to create a mirror Pod on the Kubernetes API server for each static Pod
  - This means that the pods running on a node are visible on the API server, but cannot be controlled from there
  - Note
    - The spec of a static Pod cannot refer to other API objects(ex: ServiceAccount,ConfigMap,Secret,etc..)
- Container Probes
  - A probe is a diagnostic performed periodically by the kubelet on a container
  - To perform a diagnostic, the kubelet can invoke different actions:
    - <u>ExecAction</u> (performed with the help of the container runtime)
    - <u>TCPSocketAction</u> (checked directly by the kubelet)
    - <u>HTTPGetAction</u> (checked directly by the kubelet)
  - We can learn more about probs in the Pod lifecycle doc