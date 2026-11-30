# MetalLB installation
- We are following the instructions in the metalLB site
- We need to edit the kube proxy configmap to enable strict ARP
```
kubectl edit configmap -n kube-system kube-proxy
```
- To install metallb in the cluster we should apply this manifest:
  ```
    kubectl apply -f https://raw.githubusercontent.com/metallb/metallb/v0.13.12/config/manifests/metallb-native.yaml
  ```
  - We shall note that this manifest does not activate the FRR mode
  - It will deploy a controller to handle IP address assignments
  - speaker daemonset which make the services reachable
  - Components will start but will stay idle until we deploy resources
  - There is also manifests for monitoring with prometheus
- We needed to configure the metal ips pool to address ips from the internet interface common to minikube and the machine in order to the load-balancer to function