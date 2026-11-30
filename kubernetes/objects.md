# Objects in Kubernetes
- This page explains how kubernetes objects are represented in the kubernetes API
- How we can express them in .yaml format
## Understanding Kubernetes Objects
- Peristent entities in the kubernetes system
- Kubernetes uses these entities to represent the state of your cluster
- They can describe the following:
  - What containerized apps are running (and on which nodes)
  - The resources available to those apps
  - The policies around how those apps behave, such as restart policies, upgrades, and fault-tolerance
- Kubernetes object is a "record of intent"
- Once we create a object, the kubernetes system will constantly work to ensure that object exists
- By creating an object, you are effectively telling the kubernetes system that you want your clusters workload to look like; This is your clusters desired state.
- To work with kubernetes objects - Whether to create,modify,or delete them-you'll need to use the kubernetes API.
- When you use the kubectl command-line interface,for example,the CLI makes the necessary Kubernetes API calls for you. you can also use the Kubernetes API directly in our programs using one of the Client Libraries.
## Object spec and status
- Almost every kubernetes object includes two nested object fields that govern the objects config: The object <u>spec</u> and the object <u>status</u>
- For Objects that have a <u>spec</u>, you have to set this when you create the object,providing a description of the characteristics you want the resource to have: its desired state
- The <u>status</u> describes the current state of the object,supplied and updated by the kubernetes system and its components.
- The Kubernetes control plane continually and actively manages every objects actual state to match the desired state you supplied
- Example:
    - Deployment object that can represent a app running on your cluster
    - When we create the deployment, we shall set the spec to specify that you want three replicas of the app to be running
    - The Kubernetes system reads the deployment spec and starts three instances of your desired app updating the status to match the spec
    - If any of the instances fail(a status change)
    - The kubernetes system responds to the difference between spec and status by making a correction (starting a replacement instance in this case)
## Describing a kubernetes object
- When you create an object in kubernetes, you must provide the object spec that describes its desired state, as well as some basic information about the object (such as a name)
- When you use kubernetes API to create the object (either directly or via kubectl), that API request must include that information as JSON in the request body
- Most often, you provide the information to kubectl in a file known as manifest
- By convention, this manifests are YAML (we can also use JSON format)
- Tools like kubectl convert the information from a manifest into JSON or another supported serialization format when making the API request over HTTP
- Manifest example:
  ```
    apiVersion: apps/v1
    kind: Deployment
    metadata:
      name: nginx-deployment
    spec:
      selector:
        matchLabels:
          app: nginx
      replicas: 2 # tells deployment to run 2 pods matching the template
      template:
        metadata:
          labels:
            app: nginx
        spec:
          containers:
          - name: nginx
            image: nginx:1.14.2
            ports:
            - containerPort: 80
  ```
- One way to create a deployment using a manifest like the one above is to use the <u>kubectl apply</u> passing the <u>.yaml</u> file as an argument
  ```
    kubectl apply -f https://k8s.io/examples/application/deployment.yaml
  ```
- After this, the output gets generated
### Required fields
- apiVersion
    - Which version of the kubernetes API you are using to create the object
- kind
    - kind of the object we wish to create
- metadata
    - Data that helps uniquely identify the object including a name string,UID,and optional namespace
- spec
    - What state we desire for the object
#### Spec notes
- The spec varies from object to object and it contains fields specific to that object
- As example the spec for a Pod API is different from the StatefulSet API
- The status can be also different from object to object
### Server side field validation
- The API server offers server side field validation
- This detects unrecognized or duplicate fields in an object
- It provides <u>kubectl</u> --validate, on the server side
- <u>Kubectl</u> uses the <u>--validate</u> flag to set the level of field validation
- It accepts values <u>ignore</u>,<u>warn</u> and <u>strict</u> while accepting the values <u>true</u> which is <u>strict</u> and <u>false</u> which is <u>ignore</u>
- The default validation setting for <u>kubectl</u> is <u>--validate=true</u>
#### Strict
- Strict field validation,errors on validation failure
#### Warn
- Field validation is performed, but errors are exposed as warning rather than failing the request
#### Ignore
- No server side field validation is performed
### Kubernetes Object Management
- The <u>kubectl</u> command-line tool supports several different ways to create and manage Kubernetes Objects
- We can refer to [Kubectl docs](https://kubectl.docs.kubernetes.io/) for more info about it
### Management Techniques
- We should only use one technique, mixing and matching techniques for the same object results in undefined behavior
![Techniques management](../assets/techniques-management.png)
#### Imperative Commands
- When using imperative commands a user operates directly on live objects in a cluster
- The user provides operations to the <u>kubectl</u> command as arguments or flags
- This is the recommended way to get started or to run one-off task in a cluster
- Because this technique operates directly on live objects, it provides no history of previous configurations
- Example:
    - For a instance of the nginx container
        ```
            kubectl create deployment nginx --image nginx
        ```
- Trade-offs
    - Advantages compared to object configuration
        - Commands are expressed as a single action word
        - Commands require only a single step to make changes to the cluster
    - Disadvantages compared to object configuration
        - Commands do not integrate with change review processes
        - Commands do not provide an audit trail associated with changes
        - Commands do not provide a source of records except for what is live
        - Commands do not provide a template for creating new objects
#### Imperative Object Configuration
- In imperative Object configuration, the kubectl command specifies the operation(create,replace,etc..),option flags and at least one file name
- The file specified must contain a full definition of the object in YAML or JSON format
- Warnings
  - The imperative <u>replace</u> command replaces the existing spec with the newly provided one, dropping all changes to the object missing from the configuration file
  - This approach should not be used with resource types whose specs are updated independently of the config file
  - Services of type <u>LoadBalancer</u>,for example have their <u>externalIPs</u> field updated independently from the configuration by the cluster
- Examples
  - Creating the objects defined in a configuration file
    ```
        kubectl create -f nginx.yaml 
    ```
  - Deleting the objects defined in two configuration files
    ```
        kubectl delete -f nginx.yaml -f redis.yaml
    ```
  - Update the objects defined in a config file by overwriting the live configuration
    ```
        kubectl replace -f nginx.yaml
    ```
- Trade-offs
  - Advantages compared to imperative commands
    - Object config can be stored in a source control system such as Git
    - Object config can integrate with processes such as reviewing changes before push and audit trails
    - Object config provides a template for creating new objects
  - Disadvantages compared to imperative commands
    - Object configuration requires basic understanding of the object schema
    - Object configuration required the additional step of writing a YAML file
  - Advantages compared to declarative object configuration
    - Imperative object configuration behavior is simpler and easier to understand
    - Imperative object config is more mature
  - Disadvantages compared to declarive object configuration
    - Imperative Object configuration works best on files, not directories
    - Updates to live objects must be reflected in configuration files, or they will be lost during the next replacement
#### Declarative Object Configuration
- When using declarative object configuration, a user operates on object configuration files stored locally
- However the user does not define the operations to be taken on the files
- Create,Update and delete operations are automatically detected per-object by <u>kubectl</u>
- This enables working on directories,where different operations might be needed for different objects
- Note
    - Declarative Object configuration retains changes made by other writers, even if the changes are not merged back to the object configuration file
    - This is possible by using the <u>patch</u> API operation to write only observed differences, instead of using the <u>replace</u> API operation to replace the entire object configuration
- Examples
  - Process all object configuration files in the configs directory
  - Create or patch the live objects
  - We can use first <u>diff</u> to see what changes are going to be made
  - After that we can simply apply
    ```
        kubectl diff -f configs/
        kubectl apply -f configs/
    ```
  - We can also recursely process directories
    ```
        kubectl diff -R -f configs/
        kubectl apply -R -f configs/
    ```
- Trade-offs
    - Advantages compared to imperative obejct configuration
        - Changes made directly to live objects are retained, even if they are not merged back into the configuration files
        - Declarative object configuration has better support for operating on directories and automatically detecting operation types (create,patch,delete) per-object
    - Disadvantages compared to imperative object configuration
        - Declarative object configuration is harder to debug and understand results when they are unexpected
        - Partial updates using diffs create complex merge and patch operations
### Object Names and IDs
- Each Object in your cluster has a <u>Name</u> that is unique for that type of resource
- Every kubernetes object also has a <u>UID</u> that is unique across your whole cluster
- For example, you can only have one Pod named <u>myapp-1234</u> within the same <u>namespace</u>, but you can have one pod and one deployment with the same name in the same <u>namespace</u>
- For non-unique user-provided attributes,Kubernetes provides <u>labels</u> and <u>annotations</u>
#### Names
- A client-provided string that refers to an object in a resource URL, such as <u>/api/v1/pods/some-name</u>
- Only one object of a given kind can have a given name at a time
- If you delete the object you can create a new object with the same name
- Names must be unique across all API versions of the same resource. API resources are distringuished by their API group,resource type,namespace(for namspaced resources) and name. In other words, API version is irrelevant in this context
- There are four types of commonly used name constraints for resources
    - DNS Subdomain Names
        - Most resource types require a name that can be used as a DNS subdomain name as defined in RFC 1123
        - This means that the name must
            - Contain no more than 253 characters
            - Contain only lowercase alphanumeric characters, '-' or '.'
            - Start with an alphanumeric character
            - end with a alphanumeric character
    - RFC 1123 Label Names
        - Some resources types require their names to follow the DNS label standard as defined in RFC 1123. This means the name must
            - Contain at most 63 characters
            - Contain only lowercase alphanumeric characters or '-'
            - Start with an alphanumeric characters
            - End with an alphanumeric character
    - RFC 1035 Label Names
        - Some resources types require their names to follow the DNS label standard as defined in <u>RFC 1035</u>. The name must container the following
            - Contain at most 63 characters
            - Contain only lowercase alphanumeric characters or '-'
            - Start with an alphabetic character
            - End with an alphanumeric character
    - Path Segment Names
      - Some resource types require their names to be able to safely encode as a path segment. In other words, the name may not be "." or ".." and the name may not contain "/" or "%"
      - Example of a manifest for a Pod named nginx-demo
        ```
          apiVersion: v1
          kind: Pod
          metadata:
            name: nginx-demo
          spec:
            containers:
            - name: nginx
              image: nginx:1.14.2
              ports:
              - containerPort: 80
        ```
      - Note
        - Some resource types have additional restrictions on their names
    - UIDS
      - Kubernetes systems-generated string to uniquely identify objects
      - Every object created over the whole lifetime of a kubernetes cluster has a distinct UID
      - It is intended to distinguish between historical occurrences of similar entities
      - Kubernetes UIDs are universally unique identifiers (also known as UUIDs)
      - UUIDs are standardized as ISO/IEC 9834-8 and as ITU-T X.667
### Labels and Selectors
- Labels are key/value pairs that are attached to object such as Pods
- Labels are intended to be used to specify identifying attributes of objects that are meaningful and relevant to the users
- It does not imply semantics in the core system (doesnt affect a detail of the configuration)
- Labels can be used to organize and to select subsets of objects
- Labels can be attached to objects at creation time and subquently added and modified at any time
- Each Object can have a set of key/value labels defined
- Each key must be unique for a given object
  ```
    "metadata": {
      "labels": {
        "key1" : "value1",
        "key2" : "value2"
      }
    }
  ```
- Labels allow for efficient queries and watches 
- They are ideal for use in UIs and CLIs
- Non-identifying informaiton should be recorded using annotations
#### Motivation
- Labels enable users to map their own organizational structure onto system objects in a loosely coupled fashion, without requiring client to store these mappings
- Service deployments and batch processing pipelines are often multi-dimensional entities (e.g., multiple partitions or deployments, multiple release tasks, multiple tiers,multiple micro-services per tier)
- Management often requires cross-cutting operations,which breaks encapsulation of strictly hierarchical representations, specially rigid hierarchies determined by the infrastructure rather than by users
- Example of labels
  ```
    "release" : "stable", "release" : "canary"
    "environment" : "dev", "environment" : "qa", "environment" : "production"
    "tier" : "frontend", "tier" : "backend", "tier" : "cache"
    "partition" : "customerA", "partition" : "customerB"
    "track" : "daily", "track" : "weekly"
  ```
#### Syntax and character set
- Labels are key/value pairs
- Valid label keys have two segments: optional prefix and name, separed by a slash <u>/</u>
- The name segment is required and mus tbe 63 characters or less, beginning and ending with an alphanumeric character <u>[a-z0-9A-Z]</u> with dashes (<u>-</u>),underscores (<u>_</u>),dots (<u>.</u>) and alphanumerics between
- The prefix is optional
- If specified, the prefix must be a DNS subdomain: a series of DNS labels separed by dots (<u>.</u>), not longer than 253 characters in total,followed by a slash(<u>/</u>)
- If the prefix is omitted, the label key is presumed to be private to the user
- Automated system components (ex: <u>kube-scheduler</u>,<u>kube-controller-manager</u>,<u>kube-apiserver</u>,<u>kubectl</u>,or other third-party automation) which add labels to end-user objects must specify a prefix.
- The <u>kubernetes.io/</u> and <u>k8s.io</u> prefixes are <u>reserved</u> for kubernetes core components
- Example
  ```
    apiVersion: v1
    kind: Pod
    metadata:
      name: label-demo
      labels:
        environment: production
        app: nginx
    spec:
      containers:
      - name: nginx
        image: nginx:1.14.2
        ports:
        - containerPort: 80
  ```
#### Label Selectors
- Unlike <u>names and UIDs</u>,labels do not provide uniqueness. In general, we expect many objects to carry the same label(s)
- Via a label selector, the client/user can identify a set of objects
- The label selector is the core grouping primitive in Kubernetes
- The API currently supports two types of selectors: equality-based and set-based
- A label selector can be made of multiple requirements which are comma-separated
- In the case of multiple requirements, all must be satisfied so the comma separator acts as a logical AND (&&) operator
- The semantics of empty or non-specified selectors are dependent on the context, and API types that use selectors should document the validity and meaning of them
- Note
  - For some API types, such as ReplicaSets, the label selectors of two instances must not overlap within a namespace, or the contoller can see that as conflicting instructions and fail to determine how many replicas should be present
- Caution
  - For both equality-based and set-based conditions there is no logical OR (||) operator. Ensure your filter statements are structured accordingly
#### Equality-based requirement
- Equality- or inequality-based requirements allow filtering by label keys and values
- Matching objects must satisfy all of the specified label constraints, though they may have additional labels as well
- Three kinds of operators are admitted <u>=</u>,<u>==</u>,<u>!=</u>
- The first two represent equality (and are synonyms), while the latter represents inequality. For example:
  ```
    environment = production
    tier != frontend
  ```
- The former selects all resources with key equal to <u>enviroment</u> and value equal to <u>production</u>
- The latter selects all resources with key equal to <u>tier</u> and value distinct from <u>frontend</u>, and all resources with no labels with the <u>tier</u> key
- One could filter for resources in <u>production</u> excluding <u>frontend</u> using the comma operator: <u>enviroment=production,tier!=frontend</u>
- One usage scenario for equality-based label requirement is for Pods to specify node selection criteria
- For example, the sample Pod below selects nodes with the label "<u>accelerator=nvidia-tesla-p100</u>"
  ```
    apiVersion: v1
    kind: Pod
    metadata:
      name: cuda-test
    spec:
      containers:
        - name: cuda-test
          image: "registry.k8s.io/cuda-vector-add:v0.1"
          resources:
            limits:
              nvidia.com/gpu: 1
      nodeSelector:
        accelerator: nvidia-tesla-p100
  ```
#### Set-based requirement
- Set-based label requirements allow filtering keys according to a set of values
- Three kind of operators are supported: in,notin and exists (only the key identifier)
- For example
  ```
    environment in (production, qa)
    tier notin (frontend, backend)
    partition
    !partition
  ```
  - The first line selects all resources with key equal to <u>enviroment</u> and value equal to <u>production</u> or <u>qa</u>
  - The second example selects all resources with key equal to <u>tier</u> and values other than <u>front-end</u> and <u>back-end</u>, and all resources with no labels with the <u>tier</u> key
  - The third example selects all resources including a label with key <u>partition</u>; no values are checked.
  - The fourth example selects all resources without label with key <u>partition</u>; no values are checked.
- Similarly the comma separator acts as an AND operator
- Filtering resources with a <u>partition</u> key (no matter the value) and with <u>enviroment</u> different than <u>qa</u> can be achieved using <u>partition,enviroment notin (qa)</u>
- The set-based label selector is general form of equality since <u>enviroment=production</u> is equivalent to <u>enviroment in (production)</u>
- Simarly for <u>!=</u> and <u>notin</u>
- We can mix the equality-based requirements with Set-based
  ```
    partition in (customerA, customerB),environment!=qa
  ```
#### API
- List and WATCH filtering
  - LIST and WATCH operations may specify label selectors to filter the sets of objects returned using a query parameter
  - Both requirements are permitted (presented here as they would appear in an URL query string)
    - equality-based requirements: ?labelSelector=enviroment%3Dproduction,tier%3Dfrontend
    - set-based requirements: ?labelSelector=environment+in+%28production%2Cqa%29%2Ctier+in+%28frontend%29
  - Both label selector styles can be used to list or watch resources via a REST client
  - For example, targeting <u>apiserver</u> with <u>kubectl</u> and using equality-based one way write:
    ```
      kubectl get pods -l environment=production,tier=frontend
    ```
  - or using set-based requirements
    ```
      kubectl get pods -l 'environment in (production),tier in (frontend)'
    ```
  - As already mentioned set-based requirements are more expressive
  - For instance, they can implement the OR operator on values
    ```
      kubectl get pods -l 'environment in (production, qa)'
    ```
  - or restricting negative matching via notin operator:
    ```
      kubectl get pods -l 'environment,environment notin (frontend)'
    ```
#### Set References in API Objects
- Some kubernetes objects, such as <u>services</u> and <u>replicationcontrollers</u>, also use label selectors to specify sets of other resources, such as pods
#### Service and ReplicationController
- The set of pods that a <u>service</u> targets is defined with a label selector
- The population of pods that a <u>replicationcontroller</u> should manage is also defined with a label selector
- Label selectors for both objects are defined in <u>json</u> or <u>yaml</u> files using maps, and only equality-based requirement selectors are supported:
  ```
    "selector": {
    "component" : "redis",
    }
  ```
  - or
  ```
    selector:
      component: redis
  ```
#### Resources that support set-based requirements
- Newer resources such as <u>Job</u>,<u>Deployment</u>,<u>ReplicaSet</u> and <u>DaemonSet</u>,support set-based requirements as well
  ```
    selector:
  matchLabels:
    component: redis
  matchExpressions:
    - { key: tier, operator: In, values: [cache] }
    - { key: environment, operator: NotIn, values: [dev] }
  ```
  - <u>matchLabels</u> is a map of <u>{key,value}</u> pairs
  - A single <u>{key,value}</u> in the <u>matchLabels</u> map is equivalent to an element of <u>matchExpressions</u>, whose <u>key</u> field is "key", the <u>operator</u> is "In",and the <u>values</u> array contains only "value".
  - <u>matchExpressions</u> is a list of pod selector requirements. Valid operators include In,NotIn,Exists,and DoesNotExist
  - The values set must be non-empty in the case of In and NotIn
  - All of the requirements, from both <u>matchLabels</u> and <u>matchExpressions</u> are AND together (they must all be satisfied in order to match)
##### Selecting sets of nodes
- One use case for selecting over labels is to constrain the set of nodes onto which a pod can schedule
#### Using labels effectively
- You can apply a single label to any resources, but this is not always the best practise
- There are many scenarios where multiple labels should be used to distinguish resouce sets from one another
- For instance, different apps would use different values for the <u>app</u> label,but a multi-tier app,such as the <u>guestbook example</u>, would additionally need to distinguish each tier
- The frontend could carry the following labels
```
  labels:
  app: guestbook
  tier: frontend
```
- While the redis master and replica would have different <u>tier</u> labels, and perhaps even an additional <u>role</u> label
```
labels:
  app: guestbook
  tier: backend
  role: master
```
- and
```
  labels:
  app: guestbook
  tier: backend
  role: replica
```
- The labels allow for slicing and dicing the resources along any dimension specified by a label:
```
kubectl apply -f examples/guestbook/all-in-one/guestbook-all-in-one.yaml
kubectl get pods -Lapp -Ltier -Lrole
```
- this would result in
  ```
    NAME                           READY  STATUS    RESTARTS   AGE   APP         TIER       ROLE
    guestbook-fe-4nlpb             1/1    Running   0          1m    guestbook   frontend   <none>
    guestbook-fe-ght6d             1/1    Running   0          1m    guestbook   frontend   <none>
    guestbook-fe-jpy62             1/1    Running   0          1m    guestbook   frontend   <none>
    guestbook-redis-master-5pg3b   1/1    Running   0          1m    guestbook   backend    master
    guestbook-redis-replica-2q2yf  1/1    Running   0          1m    guestbook   backend    replica
    guestbook-redis-replica-qgazl  1/1    Running   0          1m    guestbook   backend    replica
    my-nginx-divi2                 1/1    Running   0          29m   nginx       <none>     <none>
    my-nginx-o0ef1                 1/1    Running   0          29m   nginx 
  ```
- Another example
  ```
    kubectl get pods -lapp=guestbook,role=replica
  ```
- This would result in 
  ```
    NAME                           READY  STATUS   RESTARTS  AGE
    guestbook-redis-replica-2q2yf  1/1    Running  0         3m
    guestbook-redis-replica-qgazl  1/1    Running  0         3m
  ```
#### Updating labels
- Sometimes you may want to relabel existing pods and other resources before creating new resources
- This can be done with kubectl label
- If we want to label all NGINX Pods as frontend tier, run:
  ```
    kubectl label pods -l app=nginx tier=fe
  ```
  - This filters all pods with the label "app=nginx", and then labels them with the "tier=fe"
- In this example to see the labeled pods use 
  ```
    kubectl get pods -l app=nginx -L tier
  ```
### Namespaces
- In kubernetes,namespaces provides a mechanism for isolating groups of resources within a single cluster
- Names of resources need to be unique within a namespace, but not accross namespaces
- Namespace-based scoping is applicable only for namespaced objects (ex: Deployments,Services,etc..) and not for cluster-wide objects (ex: StorageClass,Nodes,PersistentVolumes,etc..)
#### When to use Multiple Namespaces
- Namespaces are intended for use in enviroments with many users spread across multiple teams, or projects
- For clusters with a few to tens of users, you should not create or think about namespaces at all
- Start using namespaces when you need the features they provide
- Namespaces provide a scope for names
- Names of resources need to be unique within a namespace, but not across namespaces
- Namespaces cannot be nested inside one another and each kubernetes resource can only be in one namespace
- Namespaces are a way to divide cluster resources between multiple users
- It is not necessary to use multiple namespaces to separate slightly different resources, such as different versions of the same software: use labels to distinguish resources within the same namespace
- Note
  - For a production cluster, consider not using the <u>default</u> namespace
  - Instead, make other namespaces and use those
#### Initial namespaces
- it has four initial namespaces
- default
  - Kubernetes includes this namespace so that you can start using your new cluster without first creating a namespace
- kube-node-lease
  - This namespace holds Lease objects (rented objects) associated with each node
  - Node leases allow the kubelet to send heatbeats so that the control plane can detect node failure
- kube-public
  - This namespace is readable by all clients (including those not authenticated)
  - This namespace is mostly reserved for cluster usage, in case that some resources should be visible and readable publicly throughout whole cluster
  - The public aspect of this namespace is only a convention, not a requirement
- kube-system
  - The namespace for objects created by the kubernetes system
#### Working with Namespaces
- Creation and deletion of namespaces are described in the Admin Guide documentation for namespaces
- Note
  - Avoid creating namespaces with the prefix <u>kube-</u>
- Viewing namespaces
  - You can list the current namespaces in a cluster using:
    ```
      kubectl get namespace
    ```
- Setting the namespace for a request
  - To set the namespace for a current request, use the <u>--namespace</u> flag
    ```
      kubectl run nginx --image=nginx --namespace=<insert-namespace-name-here>
      kubectl get pods --namespace=<insert-namespace-name-here>
    ```
- Setting the namespace preference
  - To permanently save the namespace for all subsequent kubectl commands in that context
  ```
    kubectl config set-context --current --namespace=<insert-namespace-name-here>
    # Validate it
    kubectl config view --minify | grep namespace:
  ```
#### Namespaces and DNS
- When you create a Service, it creates a corresponding DNS entry
- This entry is of the form $<Service-name>.<namespace-name>.svc.cluster.local$
- This means that if a container only uses $<service-name>$,it will resolve to the service which is local to a namespace
- This is useful for using the same configuration across multiple namespaces such as Development,Staging and Production
- If you want to reach across namespaces, you need to use the fully qualified domain name (FQDN)
- As a result, all namespace names must be valid RFC 1123 DNS labels
- Warning
  - By creating namespaces with the same name as public top-level domains, Services in these namespaces can have short DNS names that overlap with public DNS records
  - Workloads from any namespace performing a DNS lookup without a trailing dot will be redirected to those services, taking precedence over public DNS
  - To mitigate this, limit privileges for creating namespaces to trusted users
  - If required, you could additionally configure third-party security controls, such as admission webhooks, to block creating any namespace with the name of public TLDs
#### Not all objects are in a namespace
- Most kubernetes resources (ex: pods,services,replication controllers, and other) are in some namespaces
- However namespace resources are not themselves in a namespace
- And low-level resources, such as nodes and persistentVolumes, are not in any namespace
- To see which resources are or are not in a namespace:
  ```
    # In a namespace
    kubectl api-resources --namespaced=true

    # Not in a namespace
    kubectl api-resources --namespaced=false

  ```
#### Automatic labelling
- The Kubernetes control plane sets an immutable label <u>kubernetes.io/metadata.name </u>
### Annotations
- You can use Kubernetes annotations to attach arbitrary non-identifying metadata to objects
- Clients such as tools and libraries can retrieve this metadata
#### Attaching metadata to objects
- You can use either labels or annotations to attach metadata to kubernetes objects
- Labels can be used to select objects and to find collections of objects that satisfy certain conditions
- In contrast, annotations are not used to identify and select objects
- The metadata in an annotation can be small or large,structured or unstructured, and can include characters not permitted by labels
- It is possible to use labels as well as annotations in the metadata of the same object
- Annotations,like labels,are key/value maps:
  ```
    "metadata": {
  "annotations": {
    "key1" : "value1",
    "key2" : "value2"
  }
  }
  ```
- Note
  - The keys and the values in the map must be strings
- Examples of information that could be recorded in annotations:
  - Fields managed by a declarative configuration layer
    - Attaching these fields as annotations distinguishes them from default values set by clients or servers, and from auto-generated fields and fields set by auto-sizing or auto-scaling systems
  - Build,release,or image information like timestamps,release IDs,git branch,PR numbers,image hashes, and registry address
  - Pointers to logging,monitoring,analytics,or audit repositories
  - Client library or tool information that can be used for debugging purposes
    - for example, name, version, and build info
  - User or tool/system provenance information, such as URLs of related objects from other ecosystem components
  - Lightweight rollout tool metadata
    - For example config or checkpoints
  - Phone or pager numbers of persons responsible, or directory entries that specify where that information can be found, such as a team web site
  - Directives from the end-user to the implementations to modify behavior or engage non-standard features
- Instead of using annotations, you could store this type of information in an external database or directory, but that would make it much harder to produce shared client libraries and tools for deployment,management and introspection
#### Syntax and character set
- Annotations are key/value pairs
- Valid annotation keys have two segments: an optional prefix and name separed by a slash <u>/</u>
- The name segment is required and must be 63 characters or less
- It should begin and end with a alphanumeric character <u>[a-z0-9A-Z]</u> with dashes (-),underscores(_),dots(.) and alphanumerics between
- The prefix is optional
- If specified the prefix must be a DNS subdomain
  - Series of dns labels separated by dots (.),not longer than 253 characters in total, followed by a slash (<u>/</u>)
- If the prefix is omitted, the annotation key is presumed to be private to the user
- Automated system components or other third party automation which add annotations to end-user objects must specify a prefix
- <u>kubernetes.io/</u> and <u>k8s.io</u> are reserved
- Example of manifest
  ```
    apiVersion: v1
    kind: Pod
    metadata:
      name: annotations-demo
      annotations:
        imageregistry: "https://hub.docker.com/"
    spec:
      containers:
      - name: nginx
        image: nginx:1.14.2
        ports:
        - containerPort: 80
  ```
### Field Selectors
- Field Selectors let you select Kubernetes objects based on the value of one or more resource fields
- Here are some examples of field selector queries:
  - metadata.name=my-service
  - metadata.namespace!=default
  - status.phase=Pending
- This <u>kubectl</u> command selects all Pods for which the value of the <u>status.phase</u> field is <u>Running</u>:
  ```
    kubectl get pods --field-selector status.phase=Running
  ```
- Note
  - Field selectors are essentially resource filters
  - By default, no selectors/filters are applied,meaning that all resources of the specified type are selected
  - This makes the <u>kubectl</u> queries <u>kubectl get pods</u> and <u>kubectl get pods --field-selector ""</u> equivalent
#### Supported Fields
- Supported field selectors vary by Kubernetes resource type
- All resource types support the <u>metadata.name</u> and <u>metadata.namespace</u> fields
- Using unsupported field selectors produces an error. For example:
  ```
    kubectl get ingress --field-selector foo.bar=baz
  ```
  ```
    Error from server (BadRequest): Unable to find "ingresses" that match label selector "", field selector "foo.bar=baz": "foo.bar" is not a known field selector: only "metadata.name", "metadata.namespace"
  ```
#### Supported operators
- <u>=</u>
- <u>==</u>
- <u>!=</u>
  ```
    kubectl get services  --all-namespaces --field-selector metadata.namespace!=default
  ```
- note
  - set-based operators (in,notin,exists) are not supported for field selectors
#### Chainced selectors
- As with label and other selectors, field selectors can be chained together as a comma-separed list
- The following command selects all Pods for which the <u>status.phase</u> does not equal <u>Running</u> and the <u>spec.restartPolicy</u> field equals <u>Always</u>
  ```
    kubectl get pods --field-selector=status.phase!=Running,spec.restartPolicy=Always
  ```
#### Multiple resouce types
- You can use field selectors across multiple resource types
- The following command selects all statefulsets and services that are not in the default namespace:
  ```
    kubectl get statefulsets,services --all-namespaces --field-selector metadata.namespace!=default
  ```
### Finalizers
- Finalizers are namespaced keys that tell kubernetes to wait until specific conditions are met before it fully deletes resources marked for deletion
- FInalizers alert controllers to clean up resources the deleted object owned
- WHen we tell kubernetes to delete a object that has finalizers specified for it, the kubernetes API marks the object for deleting by populating <u>metadata.deletionTimestamp</u>, and returns a 202 status code 
- The target object remains in a terminating state while the control plane, or other components, take the actions defined by the finalizers
- After these actions are complete, the controller removes the relevant finalizers from the target object
- When the <u>metadata.finalizers</u> field is empty, kubernetes considers the deletion complete and deletes the object
- You can use finalizers to control garbage collection of resources
- We can define a finalizer to clean up related resources or infrastructure before the controller deletes the target resource
- We can use finalizers to control garbadge collection of objects by allerting controllers to perform specific cleanup tasks before deleting the target resource
- Finalizers dont usually specify the code to execute
- They are typically lists of keys on a specific resource similar to annotations
- Kubernetes specifies some finalizers automatically
- You can specify your own
#### How finalizers work
- When you create a resource using a manifest file, you can specify finalizers in the <u>metadata.finalizers</u> field
- When you attempt to delete the resource, the API server handling the delete request notices the values in the <u>finalizers</u> field and does the following
  - Modifies the object to add a <u>metadata.deletionTimestamp</u> field with the time you started the deletion
  - Prevents the object from being removed until all items are removed from its <u>metadata.finalizers</u> field
  - Returns a 202 status code (HTTP "Accepted")
- The controller managing that finalizer notices the update to the object setting the <u>metadata.deletionTimestamp</u>, which indicates the deletion of the object has been requested
- The controller after that attempts to satisfy the requirements of the finalizers specified for that resource
- Each time a finalizer condition is satisfied, the controller removes that key from the resources <u>finalizers</u> field
- When the <u>finalizers</u> field is emptied, an object with a <u>deletionTimestamp</u> field set is automatically deleted
- You can also use finalizers to prevent deletion of unmanaged resources
- A common example of a finalizer is <u>kubernetes.io/pv-protection</u>, which prevents accidental deletion of <u>PersistentVolume</u> objects
- When a <u>PersistedVolume</u> object is in use by a Pod, Kubernetes adds the <u>pv-protection</u> finalizer
- If you try to delete the <u>PersistentVolume</u>, it enters a <u>Terminating</u> status, but the controller cant delete it because the finalizer exists
- When the Pod stops using the <u>PersistentVolume</u>,Kubernetes clears the <u>pv-protection</u> finalizer, and the controller deletes the volume
- Note
  - When you <u>DELETE</u> an object, Kubernetes adds the deletion timestamp for that object and then immediately starts to restrict changes to the <u>.metadata.finalizers</u> field for the object that is now pending deletion
  - You can remove existing finalizers by deleting an entry from the <u>finalizers</u> list but you cannot add a new finalizer
  - You also cannot modify the <u>deletionTimestamp</u> for an object once it is set
  - After the deletion is requested, you can not resurrect this object
  - The only way to resurrect is to make a new similar object
#### Owner references,labels, and finalizers
- Like labels, owner references describe the relationships between objects in kubernetes, but are used for a different purpose
- When a controller manages objects like Pods, it uses labels to track changes to groups of related objects
- Example
  - When a job creates one or more Pods, the Job controller applies labels to those pods and track changes for any Pods in the cluster with the same label
- The Job controller also adds owner references to those Pods, pointing at the job that created the Pods
- If we delete the job while these pods are running, kubernetes uses the owner references (not labels) to determine which Pods in the cluster need cleanup
- Kubernetes also processes finalizers when it identifies owner references on a resource targeted for deletion
- In some situations, finalizers can block the deletion of dependent objects, which can cause the targeted owner object to remain for longer than expected without being fully deleted
- You should check finalizers and owner references on the target owner and dependent objects to troubleshoot the cause
- Note
  - In case objects are stuck in a deleting state, avoid manually removing finalizers to allow deletion to continue
  - Finalizers are there for a reason
  - Removing them can cause issues to the cluster
  - Only do that if you understand the purpose of the finalizer and the purpose got accomplished in another way
### Owners and Dependents
- In Kubernetes, some objects are owners of other objects
- For example, a ReplicaSet is the owner of a set of Pods
- These owned objects are dependents of their owner
- Ownership is different from the labels and selectors mechanism that some resources also use
- Example
  - Think in a Service that creates <u>EndpointsSlice</u> objects
  - Service uses labels to allow the control plane to determine which <u>EndpointSlice</u> objects are used for that Service
  - In addition to the labels, each <u>EndpointSlice</u> that is managed on behalf of a Service has an owner reference
  - Owner references help different parts of Kubernetes avoid interfering with objects they dont control
#### Owner references in object specifications
- Dependent objects have a <u>metadata.ownerReferences</u> field that references their owner object
- A valid owner reference consists of the object name and a UID within the same namespace as a dependent object
- Kubernetes sets the value of this field automatically for objects that are dependents of other objects like ReplicaSets,DaemonSets,Deployments,Jobs and CronJobs and ReplicationControllers
- You can also config this relationships manually by changing the value of this field
- However you dont usually need to and can allow kubernetes to automatically manage the Relationships
- Dependent objects also have an <u>ownerReferences.blockOwnerDeletion</u> field that takes a boolean value and controls whether specific dependents can block garbage collection from deleting their owner object
- Kubernetes automatically sets this field to <u>true</u> if a controller sets the value of the <u>metadata.ownerReferences</u> field
- You can also set the value of the <u>blockOwnerDeletion</u> field manually to control which dependents block garbage collection
- Kubernetes admission controller controls user access to change this field for dependent resources, based on the delete permissions of the owner
- This control prevents unauthorized users from delaying owner object deletion
- Note
  - Cross-namespace owner references are disallowed by design
  - Namespaced dependents can specify cluster-scoped or namespaced owners
  - A namespaced owner must exist in the same namespace as the dependent
  - If it doesnt, the owner reference is treated as absent
  - The dependent is subject to deletion once all owners are verified absent
  - Cluster-scoped dependents can only specify cluster-scoped owners
  - If a cluster-scoped dependent specifies a namespaced kind as an owner,(in v1.20+, if a cluster-scoped dependent specifies a namespaced kind as an owner) it is treated as having an unresolvable owner reference, and is not able to be garbage collected
  - In v1.20+, if the garbage collector detects an invalid cross-namespaced <u>ownerReference</u>, or a cluster-scoped dependent with an <u>ownerReference</u> referencing a namespaced kind, a warning Event with a reason of <u>OwnerRefInvalidNamespace</u> and an <u>involvedObject</u> of the invalid dependent is reported
  - You can check for that kind of Event by running <u>kubectl get events -A --field-selector=reason=OwnerRefInvalidNamespace</u>
#### Ownership and finalizers
- When you tell Kubernetes to delete a resource, the API server allows the managing controller to process any finalizer rules for the resource
- Finalizers prevent accidental deletion of resources your cluster may still need to function correctly
- For example, if you try to delete a <u>PersistentVolume</u> that is still in use by a Pod, the deletion does not happen immediately because the <u>PersistentVolume</u> that is still in use by a Pod, the deletion does not happen immediately because the <u>PersistentVolume</u> has the <u>kubernetes.io/pv-protection</u> finalizer
- The volume remains in the <u>Terminating</u> status until Kubernetes clears the finalizer, which only happens after the <u>PersistentVolume</u> is no longer bound to a Pod
- Kubernetes also adds finalizers to an owner resource when you use either <u>foreground or orphan cascading deletion</u>. In foreground deletion, it adds the <u>foreground</u> finalizer so that the controller must delete dependent resources that also have <u>ownerReferences.blockOwnerDeletion=true</u> before it deletes the owner
- If you specify an orphan deletion policy, kubernetes adds the <u>orphan</u> so that the controller ignores dependent resources after it deletes the owner object
### Recommended Labels
- You can visualize and manage kubernetes objects with more tools than kubectl and the dashboard
- A common set of labels allow tools to work interoperably, describing objects in a common manner that all tools can understand
- In addition to supporting tooling, the recommended labels describe applications in a way that can be queried
- The metadata is organized around the concept of an application
- Kubernetes is not a platform as a service (PaaS) and doesnt have or enforce a formal notion of an application
- Instead, apps are informal and described with metadata
- The definition of what an app contains is loose
- Note
  - These are recommended labels
  - They make it easier to manage applications but arent required for any core tooling
  - Shared labels and annotations share a common prefix: <u>app.kubernetes.io</u>
  - Labels without a prefix are private to users
  - The shared prefix ensures that shared labels do not interfere with custom user labels
#### Labels
- In order to take full advantage of using these labels, they should be applied on every resource object
![Recommended labels](../assets/recommended-labels.png)
- Example of stateful object
  ```
    # This is an excerpt
    apiVersion: apps/v1
    kind: StatefulSet
    metadata:
      labels:
        app.kubernetes.io/name: mysql
        app.kubernetes.io/instance: mysql-abcxzy
        app.kubernetes.io/version: "5.7.21"
        app.kubernetes.io/component: database
        app.kubernetes.io/part-of: wordpress
        app.kubernetes.io/managed-by: helm
  ```
#### Apps and Instances of Apps 
- An application can be installed one or more times into a Kubernetes cluster, sometimes even in the same namespace
- Wordpress can be installed more than once where different websites are different installations of WordPress
- The name of an app and the instance name are recorded separately
- Example with wordpress
  - <u>app.kubernetes.io/name</u> has the value <u>wordpress</u>
  - <u>app.kubernetes.io/instance</u> has the value <u>wordpress-abcxzy</u>
- This enables the app and instance of the app to be indentifiable
- Every instance of the app must have a unique name
#### Examples
- To ilustrate different ways to use these labels the following examples have varying complexity
- Examples
  - Simple Stateless Service
    - Consider the case for a simple stateless service deployed using <u>Deployment</u> and <u>Service</u> objects
    - The following two snippets represent how the labels could be used in their simplest form
    - The <u>Deployment</u> is used to oversee the pods running the application itself
      ```
        apiVersion: apps/v1
        kind: Deployment
        metadata:
          labels:
            app.kubernetes.io/name: myservice
            app.kubernetes.io/instance: myservice-abcxzy
        ...
      ``` 
    - The <u>Service</u> is used to expose the application
      ```
          apiVersion: v1
          kind: Service
          metadata:
            labels:
              app.kubernetes.io/name: myservice
              app.kubernetes.io/instance: myservice-abcxzy
          ...
      ```
  - Web App with a DataBase
    - This is a more complicated scenario
    - A web app (WebPress)
    - Using a db (Mysql)
    - Installed using helm
      - For the <u>Deployment</u> that deploys the WordPress
        ```
            apiVersion: apps/v1
            kind: Deployment
            metadata:
              labels:
                app.kubernetes.io/name: wordpress
                app.kubernetes.io/instance: wordpress-abcxzy
                app.kubernetes.io/version: "4.9.4"
                app.kubernetes.io/managed-by: helm
                app.kubernetes.io/component: server
                app.kubernetes.io/part-of: wordpress
            ...
        ```
      - The <u>Service</u> that exposes the WordPress 
        ```
          apiVersion: v1
          kind: Service
          metadata:
            labels:
              app.kubernetes.io/name: wordpress
              app.kubernetes.io/instance: wordpress-abcxzy
              app.kubernetes.io/version: "4.9.4"
              app.kubernetes.io/managed-by: helm
              app.kubernetes.io/component: server
              app.kubernetes.io/part-of: wordpress
          ...
        ```
      - The MySQL is exposed as a <u>StatefulSet</u>
        ```
          apiVersion: apps/v1
          kind: StatefulSet
          metadata:
            labels:
              app.kubernetes.io/name: mysql
              app.kubernetes.io/instance: mysql-abcxzy
              app.kubernetes.io/version: "5.7.21"
              app.kubernetes.io/managed-by: helm
              app.kubernetes.io/component: database
              app.kubernetes.io/part-of: wordpress
          ...
        ```
      - The <u>Service</u> is used to expose MySQL as part of WordPress
        ```
          apiVersion: v1
          kind: Service
          metadata:
            labels:
              app.kubernetes.io/name: mysql
              app.kubernetes.io/instance: mysql-abcxzy
              app.kubernetes.io/version: "5.7.21"
              app.kubernetes.io/managed-by: helm
              app.kubernetes.io/component: database
              app.kubernetes.io/part-of: wordpress
          ...
        ```
      - With the MySQL <u>StatefulSet</u> and <u>Service</u> you'll notice info about both MySQL and WordPress, the broader app, are included