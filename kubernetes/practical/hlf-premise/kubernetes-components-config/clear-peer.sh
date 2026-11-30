kubectl delete -f ./orgx-peer1/. 
kubectl delete -f ./orgy-peer1/. 
kubectl delete -f ./orgx-peer1-couch/. 
kubectl delete -f ./orgy-peer1-couch/. 
kubectl delete -f ./two-peer-service/. 
kubectl delete -f ./load-balancer-service/. 
sleep 20
kubectl apply -f ./orgx-peer1/. 
kubectl apply -f ./orgy-peer1/. 
kubectl apply -f ./orgx-peer1-couch/. 
kubectl apply -f ./orgy-peer1-couch/. 
kubectl apply -f ./load-balancer-service/.