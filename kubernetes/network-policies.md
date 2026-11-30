# NetworkPolicicies
- Defines the behavior of the communication between pods
## Prerequisites
- We must implement a networking solution which supports NetworkPolicy
## Two sorts of Pod Isolation
- The two are: isolation for egress and isolation for ingress
- isolation for egress
  - A pod is default non-isolated for egress (all outbound connections are allowed)
  - A pod is isolated for egress if there are any NetworkPolicy that both selects the Pod and has "Egress" in the <u>policyTypes</u>
  - The only allowed connection from the pod are those allowed by the <u>egress</u> list of some NetworkPolicy that applies to the pod for egress
  - Reply traffic is allowed
- isolation for ingress
  - A pod is default non-isolated for ingress (all inbound connections are allowed)
  - Pod is isolated for ingress if there is any NetworkPolicy that both selects the pod and has "Ingress" in its <u>policyTypes</u>
  - Reply traffic is allowed
- In order to achieve a connection between pods both the egress and ingress policies must allow it
- Example of network policy resource
  ```
    apiVersion: networking.k8s.io/v1
    kind: NetworkPolicy
    metadata: 
      name: test-network-policy
      namespace: default
    spec:
      podSelector:
        matchLabels:
          role: db
      policyTypes:
        - Ingress
        - Egress
      ingress:
        - from:
            - ipBlock:
                cidr: 172.17.0.0/16
                except:
                  - 172.17.1.0/24
            - namespaceSelector:
                matchLabels:
                  project: myproject
            - podSelector:
                matchLabels:
                  role: frontend
          ports:
           - protocol: TCP
             port: 6379
      egress:
        - to:
            - ipBlock:
                cidr: 10.0.0.0/24
          ports:
            - protocol: TCP
              port: 5978
  ```
## Behavior of to and from selectors
- There are 4 kinds of selectors that can be specified in an ingress from section or egress to section:
    - podSelector
      - Selects particular pods in the same namespace
    - namespaceSelector
      - Selects particular namespaces
    - podSelector and namespaceSelector
    - ipBlock
      - Selects particular IP CIDR ranges 
      - Should be cluster external IPS
## Default Policies
### Default deny all ingress traffic
```
---
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: default-deny-ingress
spec:
  podSelector: {}
  policyTypes:
  - Ingress
```
### Default allow all ingress traffic
```
---
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: allow-all-ingress
spec:
  podSelector: {}
  ingress:
  - {}
  policyTypes:
  - Ingress
```
### Default deny all egress traffic
```
---
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: default-deny-egress
spec:
  podSelector: {}
  policyTypes:
  - Egress
```
### Default allow all egress traffic
```
---
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: allow-all-egress
spec:
  podSelector: {}
  egress:
  - {}
  policyTypes:
  - Egress
```
### Default deny ingress and egress traffic
```
---
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: default-deny-all
spec:
  podSelector: {}
  policyTypes:
  - Ingress
  - Egress
```
## Network Traffic Filtering
- NetworkPolicy is defined for layer 4 connections (TCP,UDP and optionally SCTP)
- Other protocols such as ARP or ICMP have unknown behavior and depend uppon the network plugin used
## Targeting a range of ports
```
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: multi-port-egress
  namespace: default
spec:
  podSelector:
    matchLabels:
      role: db
  policyTypes:
    - Egress
  egress:
    - to:
        - ipBlock:
            cidr: 10.0.0.0/24
      ports:
        - protocol: TCP
          port: 32000
          endPort: 32768
```
## Target multiple namespaces
``` 
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: egress-namespaces
spec:
  podSelector:
    matchLabels:
      app: myapp
  policyTypes:
  - Egress
  egress:
  - to:
    - namespaceSelector:
        matchExpressions:
        - key: namespace
          operator: In
          values: ["frontend", "backend"]
```