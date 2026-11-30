# Cloud Controller Manager
- Cloud infrastructure technologies let you run Kubernetes on public,private and hybrid clouds
- Kubernetes believes in automated,API-driven infrastructure without tight coupling between components
- The cloud-controller-manager is a Kubernetes control plane component that embeds cloud-specific control logic
- The cloud controller manager lets you link your cluster into your cloud providers API, and separates out the components that interact with that cloud platform from components that only interact with your cluster
- By decopling the interoperanbility logic between kubernetes and the underlying cloud infrastructure, the cloud-controller-manager component enables cloud providers to release features at a different pace compared to the main Kubernetes project
- The cloud-controller-manager is structured using a plugin mechanism that allows different cloud providers to integrate their platforms with kubernetes
## Design
![Kubernetes design components](../assets/kubernetes-design-components.png)
- The cloud controller manager runs in the control plane as a replicated set of processes(usually, these are containers in Pods)
- Each cloud-controller-manager implements multiple controllers in a single process
- Note
  - You can also run the cloud controller manager as a kubernetes addon rather than as part of the control plane
## Cloud controller manager functions
- The controllers inside the cloud controller manager include:
  - Node controller
    - It is responsible for updating node objects when new servers are created in your cloud infrastructure
    - It obtains info about the hosts running inside your tenancy with the cloud provider
    - It performs the following functions:
        - Update a Node object with the corresponding server's unique identifier obtained from the cloud provider API
        - Annoting and labelling the Node object with cloud-specific information, such as the region the node is deployed into and the resources (CPU,memory,etc..)
        - Obtain the node's hostname and network addresses
        - Verifying the node's health. In case a node become unresponsive, this controller checks with your cloud providers API to see if the server has been deactivated,deleted or terminated. If the node has been deleted from the cloud, the controller deletes the Node object from your kubernetes cluster
    - Some cloud provider implementations split this into a node controller and a separate node lifecycle controller
  - Route Controller
    - It is responsible for configuring routes in the cloud appropriately so that containers on different nodes in your kubernetes cluster can communicate with each other
    - Depending on the cloud provider, the route controller might also allocate blocks of IP addresses for the Pod network
  - Service Controller
    - Services integrate with cloud infrastructure components such as managed load balancers, IP addresses, network packet filtering, and target health checking
    - The service controller interacts with your cloud provider's APIs to set up load balancers and other infrastructure components when you declare a Service resource that requires them
## Authorization
- The access that a cloud manager requires on various API objects, in order to perform its operations
- Node Controller
  - The node controller only works with Node Objects
  - It requires full acess to read and modify node objects
  - v1/Node
    - get
    - list
    - create
    - update
    - patch
    - watch
    - delete
- Route Controller
  - The route controller listens to node object creation and configures routes appropriately
  - It requires Get access to Node objects
  - v1/Node
    - get
- Service Controller
  - The service controller watches for Service object create,update and delete events and then configures Endpoints for those Services appropriately (for EndpointSlices, the kube-controller-manager manages these on demand)
  - To access Services,it requires list, and watch access
  - To update services, it requires patch and update access
  - To set up endpoint resources for the services, it requires access to create,list,get,watch and update
  - v1/Service
    - list
    - get
    - watch
    - patch
    - update
- Others
  - The implementation of the core of the cloud controller manager requires access to create Event objects, and to ensure secure operation, it requires access to create ServiceAccounts
  - v1/Event
    - create
    - patch
    - update
  - v1/ServiceAccount
    - create
  - The RBAC (This is the component that manages authorization policies. It sets the access to the API) ClusterRole for the cloud controller manager looks like:
    ```
        apiVersion: rbac.authorization.k8s.io/v1
        kind: ClusterRole
        metadata:
          name: cloud-controller-manager
        rules:
        - apiGroups:
          - ""
          resources:
          - events
          verbs:
          - create
          - patch
          - update
        - apiGroups:
          - ""
          resources:
          - nodes
          verbs:
          - '*'
        - apiGroups:
          - ""
          resources:
          - nodes/status
          verbs:
          - patch
        - apiGroups:
          - ""
          resources:
          - services
          verbs:
          - list
          - patch
          - update
          - watch
        - apiGroups:
          - ""
          resources:
          - serviceaccounts
          verbs:
          - create
        - apiGroups:
          - ""
          resources:
          - persistentvolumes
          verbs:
          - get
          - list
          - update
          - watch
        - apiGroups:
          - ""
          resources:
          - endpoints
          verbs:
          - create
          - get
          - list
          - watch
          - update
    ```
