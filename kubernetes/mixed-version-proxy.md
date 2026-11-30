# Mixed Version Proxy
- Feature from kubernetes v1.28[alpha]
- Kubernetes 1.28 includes an alpha feature that lets an API Server proxy a resource request to other peer API servers
- This is useful when there are multiple API servers running different versions of Kubernetes in one cluster (for example, during a long-lived rollout to a new release of kubernetes)
- This enables cluster administrators to configure highly available clusters that can be upgraded more safely, by directing resource requests (made during the upgrade) to correct kube-apiserver
- That proxying prevents users from seeing unexpected 404 Not Found errors that stem from the upgrade process
- This mechanism is called the Mixed Version Proxys
## Enabling the Mixed Version Proxy
- Ensure that <u>unknownVersionInteroperabilityProxy</u> feature gate is enabled when you start the API Server:
  ```
    kube-apiserver \
    --feature-gates=UnknownVersionInteroperabilityProxy=true \
    # required command line arguments for this feature
    --peer-ca-file=<path to kube-apiserver CA cert>
    --proxy-client-cert-file=<path to aggregator proxy cert>,
    --proxy-client-key-file=<path to aggregator proxy key>,
    --requestheader-client-ca-file=<path to aggregator CA cert>,
    # requestheader-allowed-names can be set to blank to allow any Common Name
    --requestheader-allowed-names=<valid Common Names to verify proxy client cert against>,

    # optional flags for this feature
    --peer-advertise-ip=`IP of this kube-apiserver that should be used by peers to proxy requests`
    --peer-advertise-port=`port of this kube-apiserver that should be used by peers to proxy requests`

    # …and other flags as usual
  ```
### Proxy transport and authentication between API servers
- The source kube-apiserver reuses the existing APIserver client authentication flags <u>--proxy-client-cert-file</u> and <u>--proxy-client-key-file</u> to present its identity that will be verified by its peer (the destination kube-apiserver)
- The destination API server verifies that peer connection based on the configuration you specify using the <u>--requestheader-client-ca-file</u> command line argument
- To authenticate the destination server's serving certs, you must configure a certificate authority bundle by specifying the <u>--peer-ca-file</u> command line argument to the source API server
### Configuration for peer API server connectivity
- To set the network location of a kube-apiserver that peers will use to proxy requests, use the <u>--per-advertise-ip</u> and <u>--peer-advertise-port</u> command line arguments to kube-apiserver or specify these fields in the API server configuration
- If these flags are unspecified, peers will use the value from either <u>--advertise-address</u> or <u>--bind-address</u> command line argument to the kube-apiserver
- If those too,are unset, the host's default interface is used
## Mixed version proxying
- When you enable mixed version proxying, the aggregation layer loads a special filter that does the following:
    - When a resource request reaches an API server that cannot serve that API (either because it is at a version pre-dating the introduction of the API or the API is turned off on the API server) the API server attempts to send the request to a peer API server that can serve the requested API
    - It does so by identifying API groups/versions/resources that the local server doesnt recognize, and tries to proxy those requests to a peer API server that i capable of handling the request
    - If the peer API server fails to responde, the source API server responds with 503 ("Service unavailable") error
- How it works under the hood:
  - When an API server receives a resource request, it first checks which API servers can serve the requested resource
  - This check happens using the internal <StorageVersion> API
    - If the resource is known to the API server that received the request (for example, <u>GET /api/v1/pods/some-pod</u>), the request is handled locally
    - If there is no internal <u>StorageVersion</u> object found for the requested resource (for example, <u>GET /my-api/v1/my-resource</u>) and the configured APIService specifies proxying to an extension API server, that proxying happens following the usual flow for extension APIs
    - If a valid internal <u>StorageVersion</u> object is found for the requested resource (for example, <u>GET /batch/v1/jobs</u>) and the API server trying to handle the request (the handling API server) has that <u>batch</u> API disabled, then the handling API server fetches the peer API servers that do serve the relevant API group/version/resource (<u>api/v1/batch</u> in this case) using the information in the fetched <u>StorageVersion</u> object. The handling API server then proxies the request to one of the matching peer kube-apiservers that are aware of the requested resource
      - If there is no peer known for that API group/version/resource, the handling API server passes the request to its own handler chain which should eventually return a 404("Not Found") response
      - If the handling API server has identified and selected a peer API server, but that peer fails to respond (for reasons such as network connectivity issues, or a data race between the request being received and a controller registering the peer's info the control plane), then the handling API server responds with a 503 ("Service unavailable") error