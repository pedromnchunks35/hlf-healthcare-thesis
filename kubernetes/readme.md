# Overview
- Kubernetes is a portable,extensible,open source platform for managing containerized workloads and services
- It facilitates both declarative configuration and automation
- It has a large, rapidly growing ecosystem
- Kubernetes services,support,and tools are widely available
## Backing in time
![Backing in time photo](../assets/backingtime-photo.png)
### Traditional Deployment Era
- Organizations ran apps on physical servers
- There was no way to define resource boundaries for apps in a physical server
- Resource allocation issues
- Some apps would take more resources than others
- The apps that did not take the resources firstly ended up performing poorly
- Solution would be run apps in different physical servers
- This wouldnt scale services and having multiple physical servers is expensive
### Virtualized deployment era
- First solution for the traditional problems
- It allowed to run multiple VMS on a single physical server CPU
- It allows apps to be isolated between VMS providing extra level of security
- It would make impossible a app to mess with other apps
- Allows better utilization of resources in a physical server
- Allows better scalability because an app can be added or updated easily
- Reduces hardware costs and much modre
- Physical resources become a cluster of disposable virtual machines
- Each VM is a full machine running all the components, including its own operating system, on top of the virtualized hardware
### Container Deployment Era
- Containers, which are similar to VMS but they have a more lightweight composure and still offer isolation
- It still has its own filesystem,share of CPU,memory,process space, etc...
- Containers are decoupled from the underlying infrastructure, they are portable across clouds and OS distributions
- Containers provide extra benefits such as:
  - Agile app creation and deployment due to container images creation compared to VM images
  - Continuous development,integration and deployment (frequent image building and deployment with quick and efficient rollbacks because there is a image immutability and track record)
  - Dep and Ops Sogregation (there is a decoupling of the apps from the infrastructure because we can create images at build/release time instead of deployment time)
  - Observability (Not only surfaces OS-level information and metrics but also app health and other signals)
  - Enviromental consistency across development,testing and production: runs the same on a laptop as it does in the cloud
  - Cloud and OS distribution portability: runs on everything(ubuntu,RHEL,CoreOS,on-premises,on major public clouds, and anywhere else)
  - Application-centric management: raises the level of abstraction from running an OS on Virtual Hardware to running an application on an OS using logical resources
  - Loosely coupled, distributed, elastic, liberated micro-services (apps are broken into smaller,independent pieces and can be deployed and managed dynamically-not a monolithic stack running on one big single-purpose machine)
  - Resource isolation: predictable app performance
  - Resource utilization: high efficiency and density
### Why kubernetes
- Containers are a good way to bundle and run your apps
- In production environment, you need to manage the containers that run the apps and ensure that there is no downtime
- It makes sure that the service is up
- Kubernetes comes to rescure this problemas by providing a framework to run distributed systems resiliently
- It takes care of scaling and failover for your app
- Provides deployment patterns and more
- It can easily manage a canary deployment for your system (software strategy that introduce new features or updates to a small subset of users before rolling them out to the entire user base, the idea is to deploy to a small group first "canaries" and monitor its performance and checking the feedback)
- It provides the following:
  - Service Discovery and Load Balancing
    - Can expose a container using DNS  name or using their own IP address
    - Case traffic to a container is high, kubernetes is able to load balance and distribute the network traffic so that the deployment is stable
  - Storage orchestration
    - Allows you to automatically mount a storage of your choice
    - The storage can be either local,public cloud providers and more
  - Automated Rollouts and RollBacks
    - We can describe the desired state for the deployed containers, and it can change the actual state to the desired state at a controlled rate
    - As a example we can automate kubernetes to create new containers for deployment, remove existing ones and adopt all their resources ro the new container
  - Automatic bin packing
    - Provide Kubernetes with a cluster of nodes that it can use to run containerized tasks
    - We can tell kubernetes how much CPU and RAM each container needs
    - Kubernetes can fit the containers into your nodes to make the best use of the resources
  - Self-Healing
    - Kubernetes restarts containers that fail
    - Replaces containers
    - Kills containers that dont respond to your user-defined health check
    - Makes sure we dont advertise them to clients until they are ready to serve
  - Secret and Configuration Management
    - Lets you store and manage sensitive information (passwords,OAuth tokens and SSH keys)
    - You can deploy and update secrets and app configuration without rebuilding your container images, and without exposing secrets in your stack configuration
  - Batch Execution
    - In addition to services, it can manage your batch and CI workloads, replacing containers that fail if desired
  - Horizontal Scaling
    - Scale your app up and down with a simple command, with a UI, or automatically based on CPU usage
  - IPv4/IPv6 dual-stack
    - Allocation of IPV4 and IPV6 addresses to Pods and Services
  - Designed for Extensibility
    - Add features to your kubernetes cluster without changing upstream source code
### What Kubernetes is not
- Kubernetes is not traditional, all-inclusive PaaS (Platform as a Service) system
- It operates at the container level rather than hardware level, it  provides some generally  applicable features  common to PaaS offerings, such  as deployment, scaling,load  balancing, and lets users integrate their logging,monitoring, and alerting solutions.
- Kubernetes is not monolithic, and these default solutions are optional  and pluggable
- Provides the  building blocks for building developer platforms, but preserves user choice and flexibility where it is important
- Does not limit the types of apps supported. Kubernetes aims to support an extremely diverse variety of workloads, including stateless,stateful,and data-processing workloads. If an app can run in a container, it should run great on kubernetes 
- Does not deploy source code and does not build  your app. Continuous Integration,delivery,and deployment (CI/CD) workflows are determined by organization cultures  and preferences   as well technical requirements.
- Does not provide app-level services, such as middleware (for example messages buses), data-processing frameworks (for example spark),dbs (for example mysql),caches,nor cluster storage systems (for example Ceph) as built-in services. Such components can run on Kubernetes, and/or can be accessed by applications running on kubernetes through portable mechanisms, such as the Open Service Broker.
- Does not dictate logging,monitoring,or alerting solutions. It provides some integrations as proof of concept, and mechanisms to collect and export metrics.
- Does not provide or mandate a configuration language/system (for example jsonnet).It provides a declarative API that may be targeted by arbitrary forms of declarative specifications.
- Does not provide nor adopt any comprehensive machine config,maintenance,management, or self-healing systems.
- Additionally,Kubernetes is not a mere orchestration system. In fact, it eliminates the need for orchestration. The technical definition of orchestration is execution of a defined workflow. In contract, kubernetes comprises a set of independent,composable control processes that continously drive the current state towards the provided desired state. It shouldnt matter how you get from A to C. Centralized control is also not required. This results in a system that is easier to use and more powerful,robust,resilient, and extensible.
[Objects in kubernetes](objects.md)
[Kubernetes Components](kubernetesComp.md)
[Kubernetes API](kubernetesApi.md)
# Cluster Architecture
![Cluster Architecture](../assets/cluster-archistecture.png)

[Nodes](nodes.md)

[Communication between nodes and the control plane](communication-nodes-control-plane.md)

[Controllers](controllers.md)

[Leases](leases.md)

[Cloud Controller Manager](cloud-controller-manager.md)

[Cgroup v2](cgroup.md)

[Container Runtime Interface(CRI)](CRI.md)

[Garbage Collection](garbage-collection.md)

[Mixed Version Proxy](mixed-version-proxy.md)
# Containers
## Containers
- Each container that you run is repeatable
- The sandardization from having dependencies included means that you get the same behavior wherever you run it
- Containers decouple apps from the underlying host infrastructure
- This makes deployment easier in different cloud or OS environments
- Each node in a kubernetes cluster runs the containers that form the Pods assigned to that node
- Containers in a pod are co-located and co-scheduled to run on the same node
## Container images
- A container image is a ready-to-run software package containing everything needed to run an app: the code and any runtime it requires,app and system libraries, and default values for any essential settings
- Containers are intended to be stateless and immutable: you should not change the code of a container that is already running
- If you have a containerized app and want to make changes, the correct process is to build a new image that includes the change, then recreate the container to start from the updated image
## Container runtimes
- A fundamental component that empowers Kubernetes to run containers effectively
- It is responsible for managing the execution and lifecycle of container within the kubernetes environment
- Kubernetes supports container runtimes such as containerd,CRI-O,and any other implementation of the kubernetes CRI (container runtime interface)
- Usually, you can allow your cluster to pick the default container runtime for a Pod
- If you need to use more than one container runtime in your cluster, you can specify the RuntimeClass for a Pod to make sure that Kubernetes runs those containers using a particular container runtime
- You can also use RuntimeClass to run different Pods with the same container runtime but with different settings

[Images section](containers-images.md)

[Container Environment Section](container-environment-section.md)

[Runtime Class section](runtime-class-section.md)

[Container lifecycle hooks](container-lifecycle-hooks.md)

# Workloads
- A workload is an app running on kubernetes
- Whether your workload is a single components or several that work together, on kubernetes you can run it inside a set of pods
- In kubernetes, a Pod represents a set of running containers on your cluster
- Kubernetes Pods have a defined lifecycle
- Example
  - Once a pod is runnig your in your cluster then a critical fault on the node where that pod is running means that all the pods on that node fail
  - Kubernetes treats that level of failure as final: You would need to create a new Pod to recover, even if the node later becomes healthy
- However, to make life considerably easier, you dont need to manage each Pod directly
- You can use <u>workload resources</u> that manage a set of pods on your behalf
- These resources are meant to config controllers that make sure the right number of the right kind of pod are running, to match the state you specified
- Kubernetes provides several built-in workload resources:
  - Deployment and ReplicaSet (which replace the legacy resource ReplicationController)
    - This is a good fit for managing a stateless app workload on your cluster, where any Pod in the Deployment is interchangeable and can be replaced if needed
  - StatefulSet 
    - lets you run one or more related Pods that do track state somehow
    - example
      - If your workload tracks records data persistently, you can run a StatefulSet that matches each Pod with a <u>PersistentVolume</u>
      - Your code, running in the Pods for that StatefulSet, can replicate data to other Pods in the same StatefulSet to improve overall resilience
  - DaemonSet
    - Defines Pods that provide facilities that are local to nodes
    - Every time you add a node to your cluster that matches the specification in a DaemonSet, the control plane schedules a Pod for that DaemonSet onto the new node
    - Each pod in a DaemonSet performs a job similar to a system daemon on a classic Unix/POSIX server
    - DaemonSet might be fundamental to the operation of your cluster, such as a plugin to run cluster networking, it might help you to manage the node, or it could provide optional behavior that enhances the container platform you are running
  - Job and CronJob
    - Provide different ways to define tasks that run to completion and then stop
    - You can use a Job to define a task that runs to completion, just once
    - You can use CronJob to run the same job multiple time according to a schedule
- We can find multiple workload resources that are third party with additional behaviors
- This provides additional features to deployment

[About pods](about-pods.md)

[Pod Lifecycle](pod-lifecycle.md)

[Init Containers](init-containers.md)

[Sidecar Containers](sidecar.md)

[Disruptions](disruptions.md)

[Ephemeral Containers](ephemeral-containers.md)

[Pod Quality of Service Classes](pod-quality-of-service-classes.md)

[User Namespaces](user-namespaces.md)

[Downward api](downward-api.md)

[workload resources](workload-resources.md)

[Deployments](deployments.md)

[Replica Set](replica-set.md)

[Stateful Set](stateful-set.md)

[Daemon Set](daemon-set.md)

[Jobs](jobs.md)

[CronJobs & other minful things](cronjobs-and-other-minful.md)

# Services,Load Balancing and Networking
[Overview](services-load-balancing-and-networking.md)

[Services](services.md)

[Ingress](ingress.md)

[Ingress controllers](ingress-controllers.md)

[Gateway API](gateway-api.md)

[EndpointSlices](endpoint-slices.md)

[Network Policies](network-policies.md)

[DNS for Services and Pods](dns-for-services-and-pods.md)
# Storage
[Volumes](volumes.md)

[Persisted volumes](persisted-volumes.md)
# Configurations
[Config best practises](config-best-practises.md)