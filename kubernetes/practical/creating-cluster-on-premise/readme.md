# Info
- Since we are deploying a non-cloud infrastructure with kubernetes we need to create a on premise cluster
- In order to achieve this more easily we will use kubeadm and try to create this locally with the host machine and also a vm
- We need to have installed in each machine kubeadm,kubelet and kubectl
- We need to disable swap for each node
- We need to open the needed ports for the control plane and also the worker node
- We need to install [cri-dockerd](https://github.com/Mirantis/cri-dockerd) as container runtime (check docs for it)
- We need to establish a pod-network-cidr that is compatible with our network add-on (which in our case will be [calico](https://docs.tigera.io/calico/latest/getting-started/kubernetes/self-managed-onprem/onpremises))
  - This is done after the init of the cluster but we recommend to download the manifest first, uncomment the CALICO_IPV4POOL_CIDR and establish the CIDR that you will use in your cluster for the pods (by changing this value ofc)
  - This CIDR in our case will be the recommended one "10.244.0.0/16"
- Init the cluster
  ```
    sudo kubeadm init --pod-network-cidr=10.244.0.0/16 --apiserver-advertise-address=192.168.1.86 --control-plane-endpoint=192.168.1.86 --cri-socket=unix:///var/run/cri-dockerd.sock
  ```
- Join the other node 
  ```
    sudo kubeadm join 192.168.1.86:6443 --token az87yp.uzpxu8o3j4fegaod        --discovery-token-ca-cert-hash sha256:6eaead38cbe3590d167d6efd6fa7d4e50d3bd263053418f58c8c319340b19f72 --cri-socket=unix:///var/run/cri-dockerd.sock
  ```
- Put a label of worker in it
  ```
    kubectl label nodes <NAME OF THE NODE> node-role.kubernetes.io/worker= 
  ```
![Nodes](../../../assets/result-premise-cluster.png)
# Task
- Setting the same load balancer structure we setted in the minikube but now in the real cluster
- We should create the resources and also apply the manifest from the metallb
  ```
    kubectl apply -f https://raw.githubusercontent.com/metallb/metallb/v0.13.12/config/manifests/metallb-native.yaml
  ```
- If everything got set correctly has the other tutorial, metallb will work just fine with l2 protocol
# Notes
- In case a node gets down we need to restart the calico node for it to register the worker node
  ```
    kubectl rollout restart daemonset calico-node --namespace=kube-system
  ```