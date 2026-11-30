# The Kubernetes API
- The core of Kubernetes' control plane is the API server
- The API server exposes an HTTP API that lets end users, different parts of your cluster and external components to communicate with one another
- The Kubernetes API lets you query and manipulate the state of API objects in kubernetes (Ex: Pods,Namespaces,ConfigMaps and Events)
- Most operations can be performed through the <u>kubectl</u> command-line interface or other command-line tools, such as <u>kubeadm</u>, which in turn use the API
- We can also use the API directly using REST calls
- There are <u>client libraries</u> in case we want to write an app that iteracts with it
## OpenAPI specification
- Complete API details are documented using OpenAPI
## OpenAPI V2
- The Kubernetes API server serves an aggregated OpenAPI v2 spec via the /openapi/v2 endpoint
- We can request the response format using request headers as follows
![Open APIv2](../assets/openAPIv2.png)
- Kubernetes uses an alternative Protobuf based serialization format for intra-cluster communication
## OpenAPI V3
- Kubernetes supports publishing a description of its APIs as OpenAPI v3
- A discovery endpoint is provided at <u>/openapi/v3</u>
- We can see a list of all group/versions available
- This endpoint only returns JSON
- These group/versions are provided in the following format:
  ```
    {
            "paths": {
                ...,
                "api/v1": {
                    "serverRelativeURL": "/openapi/v3/api/v1?hash=CC0E9BFD992D8C59AEC98A1E2336F899E8318D3CF4C68944C3DEC640AF5AB52D864AC50DAA8D145B3494F75FA3CFF939FCBDDA431DAD3CA79738B297795818CF"
                },
                "apis/admissionregistration.k8s.io/v1": {
                    "serverRelativeURL": "/openapi/v3/apis/admissionregistration.k8s.io/v1?hash=E19CC93A116982CE5422FC42B590A8AFAD92CDE9AE4D59B5CAAD568F083AD07946E6CB5817531680BCE6E215C16973CD39003B0425F3477CFD854E89A9DB6597"
                },
                ....
            }
    }
  ```
- The relative URLs are pointing to immutable OpenAPI descriptions, in order to improve client-side caching
- The proper HTTP caching headers are also set by the API server for that purpose (expires to 1 year in the future, and cache-control to immutable)
- When an obsolete URL is used, the API server returns a redirect to the newest URL
- The Kubernetes API server publishes an OpenAPI v3 spec per Kubernetes group version at the $/openapi/v3/apis/<group>/<version>?hash=<hash>$ endpoint
- The following table reveals the accepted request headers
![open api v3](../assets/openAPIv3.png)
- There is a golang client for openAPIv3
## Persistence
- Kubernetes stores the serialized state of objects by writing them into etcd
## API Discovery
- A list of all group versions supported by a cluster is published at the <u>api</u> and <u>apis</u> endpoints
- Each group version also advertises the list of resources supported via $/apis/<group>/<version>$ (ex: $/apis/rbac.authorization.k8s.io/v1alpha1$)
- These endpoints are used by kubectl to fetch the list of resources supported by a cluster
### Aggregated Discovery
- Kubernetes offers beta support for aggregated discovery
- Publishing all resources supported by a cluster throught two endpoints (<u>/api</u> and <u>/apis</u>) compared to one for every group version
- Requesting this endpoint drastically reduces the number of requests sent to fetch the discovery for the average Kubernetes cluster
- This may be accessed by requesting the respective endpoints with an accept header indicating the aggregated discovery resource: Accept: $application/json;v=v2beta1;g=apidiscovery.k8s.io;as=APIGroupDiscoveryList$
- This endpoint also supports ETag and protobuf encoding
### API groups and versioning
- To make it easier to eliminate fields or restructure resource representations, Kubernetes supports multiple API versions, each at a different API path, such as <u>/api/v1</u> or <u>/apis/rbac.authorization.k8s.io/v1alpha1</u>
- Versioning is done at the API level rather than at the resource or field level to ensure that the API presents a clear, consistent view of system resources and behavior and to enable controlling access to end-of-life and/or experimental APIs
- To make the API easier to evolve, kubernetes implements <u>API groups</u> that can be <u>enabled or disabled</u>
- API resources are distinguished by their API group, resource type,namespace and name
- The API server handles the conversion between API versions transparently: all the different versions are actually representations of the same persisted data
- The API server may serve the same underlying data through multiple API versions
- We can use the same API to read,update or delete until the beta version goes away for example
### API changes
- Any system that is successful needs to grow and change as new use cases emerge or existing ones change
- Kubernetes designed the Kubernetes API to continously change and grow
- It aims to not break compatibility with existing clients, and to maintain that compatibility for a length of time so that other projects have an opportunity to adapt
- In general, new API resources and new resource fields can be added often and frequently
- Elimination of resources or fields requires following the <u>API deprecation policy</u>
- Kubernetes makes a strong commitment to maintain compatibility for official Kubernetes APIs once they reach general availability (GA), typically at API version <u>v1</u>
- Additionally, Kubernetes maintains compability with data persisted via beta API versions of official Kubernetes APIs, and ensure that data can be converted and accessed via GA API versions when the feature goes stable
- If you adopt a beta API version, you will need to transition to a subsequent beta or stable API version once the API graduates
- The best time to do this is while the beta API is in its deprecation period, since objects are simultaneously accessible via both API versions
- Once the beta API completes its deprecation period and is no longer served, the replacement API version must be used
- Note
  - Altought Kubernetes also aims to maintain compatibility for alpha apis versions, in some circumstances this is not possible
  - In case you use a alpha version, check the release notes when making the upgrade, in case there are incompatibility issues
### API Extension
- The Kubernetes API can be extended in one of two ways:
  - Custom resources that let you declaratively define how API server should provide you chosen resource API
  - You can also extend the Kubernetes API by implementing an aggregation layer