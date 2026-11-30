# Init Containers
- Specialized containers that run before app containers in a Pod
- They can contain utilities or stup scripts not present in a app image
## Understanding init containers
- Init containers must run firstly before the others
- Case it fails to start, kubernetes will retry to init it again until it succeeds
- If we want a initContainer, we need to specify it in the Pod configuration with the field <u>initContainers</u>
- The status is returned to <u>.status.initContainerStatuses</u>
## Differences when compared with regular containers
- The resources share is different
- They do not support some specific probes
## Using init containers
- advantages
  - Can contain utilities or custom code setup that are not in another images
    - Sometimes the image itself is so basic that it is pretty light (a image that uses sed,awk,python or dig for example) 
  - The app image builder and deployer roles can work independently without the need to jointly build a single app image
  - Init containers can run with a different view of the filesystem than app containers in the same Pod
    - They can have access to <u>Secrets</u> that the app containers cannot access
  - They can also offer a way to block or delay the app container until the preconditions are met
  - Init Containers can securely run utilities or custom code that would put the main app in danger.. so this way we can securely sogregate it
## Examples
- Some ideas for how to use init containers
  - We can wait a Service to be created, using a shell one-line command like:
    ```
      for i in {1..100}; do sleep 1; if nslookup myservice; then exit 0; fi; done; exit 1
    ```
  - We can register a pod using the api
    ```
      curl -X POST http://$MANAGEMENT_SERVICE_HOST:$MANAGEMENT_SERVICE_PORT/register -d 'instance=$(<POD_NAME>)&ip=$(<POD_IP>)'
    ```
  - We can wait before the app container
    ```
      sleep 60
    ```
  - Clone a git rep into a volume
  - Place values into a config file and use a template tool to dynamically generate a config file for the main app container
## Init containers in use
- Example of a pod with 2 init containers
- The first waits for <u>myservice</u> and the second wait for <u>mydb</u>
- Once both init containers complete, the Pod runs the app container from its spec section
## Detailed behavior
- During Pod Startup, the kubelet delays running init containers until the networking and storage are ready
- After, the init containers are runned in the order of the <u>spec</u> parameter
- Each init container must sucessfully run before a container starting
- In case of failure, the behavior of the removal is described in its <u>restartPolicy</u>
- A Pod cannot be <u>Ready</u> until all init containers have succeeded
- The port of the init container are not aggregated under a Service
- A pod initializing is in <u>Peding</u> state but the condition <u>Initialized</u> is still false
- Case the Pod restarts or gets restarted, all init containers must execute again
- Changes to the init container are limited to the container image field. Changing it is equivalent to restart the Pod
- Due to the ability of restarting, code that outputs files should take into conscious that the last file may still exist
- Init container have all the fields of an app container but it cannot have <u>readinessProbe</u>
- We can use <u>activeDeadlineSeconds</u> to prevent the containers from falling over. This includes all the containers
- It is recommended to use it only when the app is a job, because the property will prevail even after the initcontainer finishing, which means that it will kill the other containers afterwards that are not init containers
- The name of the app and init container must be unique
- Validation error is thrown case it is not
## Resource sharing within containers
- Order of execution is init,sidecar and app containers
- Rules
  - The highest limit of the init containers is the effective init request/limit
  - The pod effective request/limit for a resource is the higher of:
    - The sum of all app containers request/limit for a resource
    - The effective init request/limit for a resource
  - Scheduling is done based on effective requests/limits, which means init containers can reserve resources for init that are not used in the life of the pod
  - The QoS tier of the Pod effective QoS the QoS tier for init containers and app containers
- Quota and limits are applied based on the effective Pod request and limit
- Pod level control groups (cgroups) are based on the effective Pod request and limit, the same as the scheduler
## Pod restart reasons
- A pod can restart, causing re-execution of init containers, for the following reasons:
  - The Pod infrastructure is restarted
    - This is uncommon and it would require root acess to nodes
  - All containers are terminated and restartPolicy is Always, forcing restart and init container completion record is lost due to garbage collection
- The Pod will not be restarted when the init container image is changed, or the init container completition record has been lost due to garbage collection
- Check the kubernetes version for more info