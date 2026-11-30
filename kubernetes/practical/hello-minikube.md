# Before beginning
- Install minikube
# Creating minikube cluster
```
minikube start
```
- we can see the minikube dashboard using
```
minikube dashboard
```
- Run a deployment
```
kubectl create deployment hello-node --image=registry.k8s.io/e2e-test-images/agnhost:2.39 -- /agnhost netexec --http-port=8080
```
- view the deployment
```
kubectl get deployments
```
- Check the pods
```
kubectl get pods
```
- View events
```
kubectl events
```
- Check cluster config
```
kubectl config view
```
- Get the logs from the container
```
kubectl logs (name of the pod)
```
## Create a Service
- The Pod is only acessible internally
- To expose it we can use a service
```
kubectl expose deployment hello-node --type=LoadBalancer --port=8080
```
- With the --type=LoadBalancer we are exposing the service outside of the cluster
- Check service
```
kubectl get services
```
- The service is pending because this isnt a cloud provider
- To access the service:
```
minikube service hello-node 
```
# Enable addons
- List the addons using
```
minikube addons list
```
- Enable for example the metrics-server
```
minikube addons enable metrics-server
```
- We can see that it is getting added by using the following command (we need to specify if we want to see pods or services)
```
kubectl get pod,svc -n kube-system
```
- We can query metrics now for example using this: (because we enabled the metrics)
```
kubectl top pods
```
# Clean up
- To clean we need to delete the service and the deployment
```
kubectl delete service hello-node
kubectl delete deployment hello-node
```
- after we can stop minikube