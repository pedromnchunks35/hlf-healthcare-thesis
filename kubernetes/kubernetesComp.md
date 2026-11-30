# Kubernetes Components
- When we deploy kubernetes, we get a cluster
- A kubernetes cluster consist of a set of worker machines, called nodes, that run containerized apps
- Every cluster has at least one worker node
- The worker node(s) host the Pods that are the components of the app workload
- The control plane manages the worker nodes and the pods in the cluster
- In production, the control plane usually runs across multiple computers and a cluster usually runs multiple nodes
- This way we provide fault-tolerance and high availability
![Kubernetes components](../assets/components-of-kubernetes.svg)
## Control Plane Components
- The control plane components make global decisions about the cluster ( for example scheduling)
- It detects and responds to cluster events (starting a new pod when the replicas field is unsatisfied for example)
- Control plane components can be run on any machine in the cluster
- For simplicity, set up scripts typically start all plane components on the same machine
- We should not run user containers in this machine
### kube-apiserver
- The API server is a component of the Kubernetes control plane that exposes the Kubernetes API
- The API server is the front end for the Kubernetes control plane
- The main implementation of a Kubernetes API server is <u>kube-apiserver</u>
- This implementation is designed to scale horizontally
- We can run multiple instances of it and balance traffic between those instances
### etcd
- Consistent and highly-available key value store used as Kubernetes'backing store for all cluster data
- If your Kubernetes cluster uses etcd as its backing store, make sure you have a <u>back up</u> plan for the data
- You can find in-depth info about etcd in the official <u>documentation</u>
### kube-scheduler
- Control plane component that watches for newly created Pods with no assigned node, and selects a node for them to run on
- Factors taken into account for scheduling decisions include:
  - Individual and collective resource requirements
  - hardware/software/policy constraints
  - Affinity and anti-affinity specifications
  - Data locality
  - Inter-workload interference
  - Deadlines
### kube-controller-manager
- Component that runs controller processes
- Each controller is a separate process, but to reduce complexity, they are all compiled into a single binary and run in a single process
- There are many different types of controllers
  - Node controller: Responsible for noticing and responding when nodes go down
  - Job controller: watches for job objects that represent one-off tasks, then creates pods to run those tasks to completion
  - EndpointSlice controller: Populates EndpointSlice objects (to provide a link between Service and Pods)
  - ServiceAccount controller: Create default ServiceAccounts for new namespaces
  - Etc...
### cloud-controller-manager
- Component that embeds cloud-specific control logic
- It lets you link your cluster into your cloud provider's API
- It sogregates components that communicate with cloud and those that only communicate with the cluster
- It only run components that are specific to the cloud provider
- If you dont use the cloud, then the cluster will not have this controller
- It also combines all the processes needed to a single binary and single process
- We can also run it horizontally to improve performance
- The following controllers can have cloud provider dependencies
  - Node controller
    - For checking the cloud provider to determine if a node has been deleted in the cloud after it stops responding
  - Route controller
    - For setting up routes in the underlying cloud infrastructure
  - Service controller
    - For creating,updating and deleting cloud provider load balancers
## Node Components
- Node components run on every node, maintaining running pods and providing the Kubernetes runtime enviroment
### kubelet
- An agent that runs on each node in the cluster
- It makes sure that containers are running in a Pod
- The <u>kubelet</u> takes a set of PodSecs that are provided through various mechanisms 
- It ensures that the containers described in those PodSepcs are running and healthy
- The kubelet doesnt manage containers which were not created by Kubernetes
### kube-proxy
- A network proxy that runs on each node in your cluster
- It implements part of the Kubernetes Service concept
- <u>kube-proxy</u> maintains network rules on nodes
- These network rules allow network communication to your Pods from network sessions inside or outside of your cluster
- kube-proxy uses the operating system packet filtering layer if there is one and its available, otherwise kube-proxy forwards the traffic itself
### Container runtime
- Fundamental component that empowers Kubernetes to run containers effectively
- It is responsible for managing the execution and lifecycle of containers within the kubernetes environment
- Kubernetes supports container runtimes such as containerd,CRI-O,and any other implementation of the <u>Kubernetes CRI (Container Runtime Interface)</u>
### Addons
- Addons use Kubernetes resources (DaemonSet,Deployment,etc..) to implement cluster features
- Because these are providing cluster-level features, namespaced resources for addons belong within the <u>kube-system</u> namespace
### DNS
- While the other addons are not stricly required
- All Kubernetes clusters should have <u>cluster DNS</u>. Many examples reny on it
- Cluster DNS is a DNS server, in addition to the other DNS server(s) in your enviroment, which serves DNS records for Kubernetes services
- Containers started by kubernetes automatically include this DNS server in their DNS searches
### Web UI (Dashboard)
- <u>Dashboard</u> is a general purpose, web-based UI for Kubernetes clusters
- It allows users to manage and troubleshoot apps running in the cluster,as well as the cluster itself
### Container Resource Monitoring
- <u>Container Resource Monitoring</u> records generic time-series metrics about containers in a central database, and provides a UI for browsing that data
### Cluster-level Logging
- Mechanism responsible for saving container logs to a central log store with search/browsing interface
### Network Plugins
- Software components that implement the container network interface (CNI) specification
- They are responsible for allocating IP addresses to pods and enabling them to communicate with each other within the cluster