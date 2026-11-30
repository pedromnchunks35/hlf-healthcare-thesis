# Deploy an app
```
kubectl create deployment kubernetes-bootcamp --image=gcr.io/google-samples/kubernetes-bootcamp:v1
```
- If we enable proxy we can get cluster data by http 
```
kubectl proxy
```
- Get data like for example
```
curl http://localhost:8001/version
```
- Exposing a service using nodePort
```
kubectl expose deployment/kubernetes-bootcamp --type="NodePort" --port 8080
```
- We can see the labels of the deployment using "kubectl describe deployment"
- After we can query pods info with a label like for example
```
kubectl get pods -l (label)
```
- The same goes for services
- We can apply a new label like the following:
```
kubectl label pods "$POD_NAME" version=v1
```
# Scaling
- You can scale your app using something like 
  ```
  kubectl scale deployments/kubernetes-bootcamp --replicas=4
  ```
- for scaling down we do the same but we change the replicas field to a number that is less than the current
# Update
- The scalling that we did is also a update
- In case we make a mistake making a update we can rollout like this:
  ```
   kubectl rollout undo deployments/kubernetes-bootcamp
  ```