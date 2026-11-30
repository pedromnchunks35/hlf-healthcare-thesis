# Before beginning
- The tutorial recommends that we have a multi node cluster
- With minikube we can create a cluster with 2 nodes using: minikube start --nodes 2
# Starting
- We applied the configuration files present in the directory associated to this tutorial
- In the config file as we can see we associated the configmap to the volume that we created for redis
- We can see more info about it using describe like this: "kubectl describe configmap/example-redis-config"
- If we add "maxmemory" and "maxmemory-policy" to the configmap it will config some opts of redis
- Note that this configuration is set in the configmap that is then wrapped to a redis.config in the presented volume
- After putting the new configuration into the file if we reload the config and delete the pod and create it again the configuration will take affect
- We can see it by using "kubectl exec -it redis -- redis-cli"
- After we write "CONFIG GET maxmemory"
- As we can see now it has 2mb because we added "maxmemory 2mb"