# Container Runtime Interface (CRI)
- It is a plugin interface wich enables the kubelet to use a wide variety of container runtimes, without having the need to recompile the cluster components
- You need a working container runtime on each Node in your cluster, so that the kubelet can launch Pods and their containers
- The Container Runtime Interface (CRI) is the main protocol for the communication between the kubelet and Container Runtime
- The Kubernetes Container Runtime interface (CRI) defines the main gRPC protocol for the communication between the node components kubelet and container runtime
## API
- Feature from kubernetes v1.23[stable]
- The kubelet acts as a client when connecting to the container runtime via gRPC
- The runtime and image service endpoints have to be available in the container runtime
- This can be configured separately within the kubelet by using the <u>--image-service-endpoint</u> command line flags
- For Kubernetes v1.28, the kubelet prefers to use CRI v1
- If a container runtime does not support v1 of the CRI, then the kubelet tries to negotiate any older supported version
- The v1.28 kubelet can also negotiate CRI <u>v1alpha2</u>, but this version is considered as deprecated
- If the kubelet cannot negotiate a supported CRI version, the kubelet gives up and does not register as a node
## Upgrading
- When upgrading kubernetes, the kublet tries to automatically select the latest CRI version on restart of the component
- If that fails, then the fallback will take place as mentioned above
- If gRPC re-dial was required because the container runtime has been upgraded, then the containter runtime must also support the initially selected version or the redial is expected to fail
- This requires a restart of the kubelet