# Downloading Istio
curl -L https://istio.io/downloadIstio | sh -
- Move the originated file to the directory we wish to retain it
- Add it in the $PATH 
- We will firstly use the demo profile for testing
- Installing the istio itself
  ```
    istioctl install --set profile=demo -y
  ```
- Add a namespace label to instruct istio to inject the sidecar proxies when we deploy our app later
  ```
  kubectl label namespace default istio-injection=enabled
  ```
## Make use of example application
- Deploy the sample app `BookInfo`
  ```
    kubectl apply -f samples/bookinfo/platform/kube/bookinfo.yaml
  ```
- We can associate the app with the istio gateway
  ```
     kubectl apply -f samples/bookinfo/networking/bookinfo-gateway.yaml
  ```
  - Since external load balancers are not established we only can access it using the nodePort
## Lets try on premise now
- We will activate the existing components on the hlf-premise
- Since it is not working for services we will deploy existing samples and make inverse engineering
- We discovered that istio blocks nmap probes
- Also that we need to stricly follow the conventions of ports naming because if we dont put the correct protocol in the prefix of the port names of each service then it will get blocked
- After several attempts it finally worked