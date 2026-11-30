# Container Environment
- This page describes the resources available to Containers in the Container environment
- The kubernetes container environment provides several important resources to Containers:
  - A filesystem, wich is a combination of an image and one or more volumes
  - Information about the container itself
  - Information about other objects in the cluster
## Container information
- THe hostname of a container is the name of the Pod in wich the Container is running
- It is available through the <u>hostname</u> command or the <u>gethostname</u> call in libc
- The Pod name and namespace are available as environment variable through the <u>downward API</u>
- User defined environment variables from the Pod definition are also available to the Container, as are any environment variables specified statically in the container image
## Cluster Information
- A list of all services that were running when a Container was created is available to that Container as environment variables
- This list is limited to services within the same namespace as the new Container's Pod and Kubernetes control plane services
- For a service named <u>foo</u> that maps to a Container named <u>bar</u>, the following variables are defined
  ```
  FOO_SERVICE_HOST=<the host the service is running on>
  FOO_SERVICE_PORT=<the port the service is running on>
  ```
- Services have dedicated IP addresses and are available to the Container via DNS, if <u>DNS addon</u> is enabled
