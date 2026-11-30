![Ingress 1](../assets/ingress1.jpg)
![Ingress 2](../assets/ingress2.jpg)
![Ingress 3](../assets/ingress3.jpg)
![Ingress 4](../assets/ingress4.jpg)
![Ingress 5](../assets/ingress5.jpg)
![Ingress 6](../assets/ingress6.jpg)
![Ingress 7](../assets/ingress7.jpg)
- Continuation here because we are ending up the handmade abstracts
- We can use the secret then like this:
  ```
    apiVersion: networking.k8s.io/v1
    kind: Ingress
    metadata:
      name: tls-example-ingress
    spec:
      tls: 
      - hosts:
          - https-example.foo.com
        secretName: testsecret-tls
      rules:
      - host: https-example.foo.com
        http:
          paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: service1
                port:
                  number: 80
  ```
## Updating an ingress
- You can do it by editing the resource using "kubectl edit ingress (name of the ingress)"
- You can also do it by editing the manifest directly and using "kubectl replace -f"