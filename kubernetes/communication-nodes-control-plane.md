# Communication between Nodes and the Control Plane
- This document catalogs the communication paths between the API server and the kubernetes cluster
- The intent is to allow users to customize their installation to harden the network configuration such that the cluster can be run on an untrusted network (or on a public IPs on a cloud provider)
## Node to Control Plane
- Kubernetes has a "hub-and-spoke" API pattern
- All API usage from nodes (or the pods they run) terminates at the API server
- None of the other control plane components are designed to expose remote services
- The API server is configured to listen for remote connections on a secure HTTPS port (typically 443) with one or more forms of client <u>authentication</u> enabled
- One or more forms of authorization should be enabled, especially especially if anonymoys requests or service account tokens are allowed
- Nodes should be provisioned with public root certificate for the cluster such that they can  connect securely to the API server along with valid client credentials
- A good approach is that the client credentials provided to the kubelet are in the form of a client certificate
- We shall see kubelet TLS bootstrapping for automated provisioning of kubelet client certiciates
- Pods that wish to connect to the API server do so securely by leveraging a service account so that kubernetes will automatically inject the public root certificate and a valid bearer token into the pod when it is instantiated
- The <u>kubernetes</u> service (in <u>default</u> namespace) is configured with a virtual IP address that is redirected (via <u>kube-proxy</u>) to the HTTPS endpoint on the API server
- The control plane components also communicate with the API server over the secure port
- As a result, the default operating mode for connections from the nodes and pod running on the nodes to the control plane is secured by default and can run over untrusted and/or public networks
## Control plane to node
- There are two primary communication paths from the control plane (the API server) to the nodes
- The first is from the API server to the kubelet process which runs on each node in the cluster
- The second is from the API server to any node, pod, or service through the API server's proxy functionality
## API server kubelet
- The connections from the API server to the kubelet are used for:
    - Fetching logs for pods
    - Attaching (usually through <u>kubectl</u>) to running pods
    - Providing the kubelets port-forwaring functionality
- These connections terminate at the kubelets HTTPS endpoint
- By default, the API server does not verify the kubelets serving certificate, which makes the connection subject to man-in-the-middle attacks and unsafe to run over untrusted and/or public networks
- To verify the connection we need to provide the root certificate using <u>--kubelet-certificate-authority</u> to verify the kubelet serving certificate
- We can also use SSH tunneling between the API server and kubelet if required to avoid connecting over an untrusted or public network
- Kubelet authentication and/or authorization should be enabled to secure the kubelet API
## API server to nodes,pods and services
- The connections from the API server to a node,pod  or service default to plain HTTP connections which means they are not authenticated or encrypted
- They can run over a secure HTTPS connection by prefixing <u>https:</u> to the node,pod or service name in the API URL, but they will not validate the certificate provided by the HTTPS endpoint nor provide client credentials
- So, while the connection will be encrypted, it will not provide guarantees of integrity
- These connections are not currently safe to run over untrusted or public networks
## SSH tunnels
- Kubernetes supports SSH tunnels to protect the control plane to nodes communication paths
- With this config the api server initiates an SSH tunnel to each node in the cluster and passes all traffic destined for a kubelet,node,pod or service through the tunnel
- This tunnel ensure that the traffic is not exposed outside of the network in which the nodes are running
- Note
  - This feature is deprecated, we shall not use it unless we know what we are doing
  - We should use Konnectivity Service instead
## Konnectivity Service
- Feature from kubernetes v1.18[beta]
- As a replacement to the SSH tunnels, the konnectivety service provides TCP level proxy for the control plane to cluster communication
- The konnectivity service conists of two parts:
  - The konnectivity server in the control plane network and the konnectivity server in the control plane network and the konnectivity agents in the nodes network
  - The konnectivity agents initiate connections to the konnectivity server and maintain the network connections
- After enabling konnectivity service, all control plane to nodes traffic goes through these connections
- There are tutorials for this matters