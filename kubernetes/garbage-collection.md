# Garbage Collection
- Garbage collection is a collective term for the various mechanisms kubernetes uses to clean up cluster resources
- This allow the clean up of resources like the following:
  - Terminated Pods
  - Completed Jobs
  - Objects Without Owner References
  - Unused Containers and Container Images
  - Dynamically provisioned PersistentVolumes with a StorageClass reclaim policy of Delete
  - Stale or expired CertificateSigningRequests (CSRs)
  - Nodes deleted in the following scenarios
    - On a cloud when the cluster uses a <u>cloud controller manager</u>
    - On-premises when the cluster uses an addon similar to a cloud controller manager
  - <u>Node Lease Objects</u>
## Owners and dependents
- Many objects in kubernetes link to each other through <u>owner references</u>
- Owner references tell the control plane which objects are dependent on others
- Kubernetes uses owner references to give the control plane, and other API client, the opportunity to clean up related resources before deleting an object
- In most cases, kubernetes manages owner references automatically
- Ownership is different from the labels and selectors mechanism that some resources also use
- Example
  - Considere a <u>Service</u> that creates <u>EndpointSlice</u> objects
  - The service uses labels to allow the control plane to determine which <u>EndpointSlice</u> objects are used for that Service
  - In addition to the labels, each <u>EndpointSlice</u> that is managed on behalf of a Service has an owner reference
  - Owner references help different parts of Kubernetes avoid interfering with objects they dont control
- Note
  - Corss-namespace owner references are disallowed by design
  - Namespaced dependents can specify cluster-scoped or namespaced owners
  - A namespaced owner must exist in the same namespace as the dependent
  - If it does not, the owner reference is treated as absent, and the dependent is subject to deletion once all owners are verified absent
  - Cluster-scoped dependents can only specify cluster-scoped owners
  - In v1.20+ if a cluster-scoped dependent specifies a namespaced kind as an owner, it is treated as having an unresovable owner reference, and is not able to be garbage collected
  - In v1.20+, if the garbage collector detects an invalid cross-namespace <u>ownerReference</u>, or a cluster-scoped dependent with an <u>ownerReference</u> referencing a namespaced kind, a warning Event with a reason of <u>OwnerRefInvalidNamespace</u> and an <u>involvedObject</u> of the invalid dependent is reported
  - You can check for that kind of event by running <u>kubectl get events -A --field-selector=reason=OwnerRefInvalidNamespace</u>
## Cascading deletion
- Kubernetes checks for and deletes objects that no longer have owner references, like pods when we delete a ReplicaSet
- When you delete an object, you can control whether kubernetes deletes the object's dependents automatically, in a process called <u>cascading deletion</u>
- There are 2 types of cascading deletion
  - Foreground cascading deletion
  - Background cascading deletion
- You can also control how and when garbage collection deletes resources that have owner references using kubernetes finalizers
### Foreground cascading deletion
- In this case, the owner object you are deleting first enters a deletion in progress state
- In this state the following happens to the owner object:
  - The kubernetes API server sets the object's <u>metadata.deletionTimestamp</u> field to the time the object was marked for deletion
  - The kubernetes API server also sets the <u>metadata.finalizers</u> field to <u>foregroundDeletion</u>
  - The object remains visible through the kubernetes API until the deletion process is complete
- After the owner object enters the deletion in progress state, the controller deletes the dependents
- After deleting all the dependent objects, the controller deletes the owner object
- At this point, the object is no longer visible in the Kubernetes API
- During foreground cascading deletion, the only dependents that block owner deletion are those that have the <u>ownerReference.blockOwnerDeletion=true</u> field
### Background cascading deletion
- In background cascading deletion, the Kubernetes API server deletes the owner object immediately and the controller cleans up the dependent objects in the background
- By default, kubernetes uses background cascading deletion unless you manually use foreground deletion or choose to orphan the dependent objects
### Orphaned dependents
- When kubernetes deletes an owner object, the dependents left behind are called orphan objects
- By default, kubernetes deletes dependent objects
## Garbage collection of unused containers and images
- The <u>kubelet</u> performs garbage collection on unused images every five minutes
- On unsued containers every minute
- You should avoid using external garbage collection tools, as these can break the kubelet behavior and remove containers that should exist
- To config options for unused container and image garbage collection, tune the kubelet using a config file and change the parameters related to garbage collection using the <u>kubeletConfiguration</u> resource type
### Container Image Lifecycle
- Kubernetes manages the lifecycle of all images through its image manager. This is part of the kubelet, with the cooperation of cadvisor
- The kubelet considers the following disk usage limits when making garbage collection decisions:
  - <u>HighThresholdPercent</u>
  - <u>LowThresholdPercent</u>
- Disk usage above the configured <u>HighThresholdPercent</u> value triggers garbage collection, which deletes images in order based on the last time they were used, starting with the oldest first
- The kubelet deletes images until disk usage reaches the <u>LowThresholdPercent</u> value
### Container garbage collection
- The kubelet garbage collects unused containers based on the following variable which you can define:
  - MinAge
    - The minimum age at which the kubelet can garbage collect a container: Disable by setting to 0
  - MaxPerPodContainer
    - The maximum number of dead containers each Pod can have. Disable by setting to less than 0
  - MaxContainers
    - The maximum number of dead containers the cluster can have. Disable by setting to less than 0
- In addition to these variables, the kubelet garbage collects unidentified and deleted containers, typically starting with the oldest first
- <u>MaxPerPodContainer</u> and <u>MaxContainers</u> may potentially conflict with each other in situations where retaining the maximum number of container per Pod (<u>MaxPerPodContainer</u>) would go outside the allowable total of global dead containers (<u>MaxContainers</u>).
- In this situation, the kubelet adjusts <u>MaxPerPodContainer</u> to address the conflict
- A worst-case scenario would be to downgrade <u>MaxPerPodContainer</u> to 1 and evict the oldest containers
- Additionally, containers owned by pods that have been deleted are removed once they are older than <u>MinAge</u>
- Note
  - The kubelet only garbage collects the containers it manages
## Configuring garbage collection
- You can tune garbage collection of resources by configuring options specific to the controllers managing those resources