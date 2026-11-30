# Gateway api
- To make network services available
- It is a add-on that provide dynmic infrastructure provisioning and advanced traffic routing
## Design principles
- Role-oriented 
  - Gateway API kinds are modeled after organizational roles that are responsible for managing kubernetes service networking:
    - Infrastructure Provider
      - Manages infrastructure that allows multiple isolated clusters to serve multiple tenants (ex: cloud provider)
    - Cluster Operator
      - Manages clusters and is typically concerned with policies,network access, app permissions,etc...
    - Application Developer
      - Manages an app running in a cluster and is typically concerned with app-level config and Service composition
- Portable
  - Specifications are defined as custom resources so it get supported by many implementations
- Expressive
  - Gateway API kinds support functionality for common traffic routing such as header-based matching,traffic weighting and others that would only be possible in <u>Ingress</u> by custom annotations
- Extensible
  - Allows custom resources to be linked at various layers of the API
  - Customization is possible at certain places
## Resource Model
- It has 3 API kinds:
  - GatewayClass
    - Defines the gateways with common configuration and managed by a controller that implements this class
  - Gateway
    - Defines a instance of traffic handling such as cloud load balancer
  - HTTPRoute
    - Defines HTTP rules for mapping traffic from a gateway listener to a representation of backend network endpoints (represented as a Service)
### GatewayClass
- Used to specify the controller
- example:
  ```
   apiVersion: gateway.networking.k8s.io/v1
   kind: GatewayClass
   metadata:
    name: example-class
   spec:
    controllerName: example.com/gateway-controller
  ```
### Gateway
- Describes instance of traffic handling
- Defines a network endpoint that can be used for processing traffic
- May represent a cloud load balancer or an in-cluster proxy server
- example
  ```
    apiVersion: gateway.networking.k8s.io/v1
    kind: Gateway
    metadata:
      name: example-gateway
    spec:
      gatewayClassName: example-class
      listeners:
      - name: http
        protocol: HTTP
        port: 80
  ```
### HTTPRoute
- specified routing behavior of HTTP requests from a Gateway
- example
  ```
    apiVersion: gateway.networking.k8s.io/v1
    kind: HTTPRoute
    metadata:
      name: example-httproute
    spec:
      parentRefs:
      - name: example-gateway
      hostnames:
      - "www.example.com"
      rules:
      - matches:
        - path:
            type: PathPrefix
            value: /login
        backendRefs:
        - name: example-svc
          port: 8080
  ```
  - In this example HTTP traffic from Gateway <u>example-gateway</u> with the host header set to <u>www.example.com</u> and path <u>/login</u> will be routed to Service <u>example-svc</u> on port 8080
## Request flow
- How traffic is routed to a Service using a Gateway and an HTTPRoute
![Gateway and httpRoute routing](../assets/gateway-and-httproute-routing.png)
- Request flow for a gateway implemented as a reverse proxy(retrieving resources on behalf of the client from one or more servers): 
  - 1. Client starts to prepare an HTTP request for the URL http://www.example.com
  - 2. Client DNS resolves that ip to one or more ip associated with the gateway
  - 3. Client sends a request to the Gateway IP address and uses the same header to match a config and also the attacked HTTPRoute
  - 4. Optionally the reverse proxy can perform request header and/or path matching based on match rules of the HTTPRoute
  - 5. Optionally the reverse proxy can modify the request (add or remove headers based on filter rules of the HTTPRoute)
  - 6. Reverse proxy forwards the request to one or more backends