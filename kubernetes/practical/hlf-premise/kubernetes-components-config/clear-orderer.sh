kubectl delete -f ./orgx-orderer/. 
kubectl delete -f ./orgy-orderer/. 
kubectl delete -f ./orgz-orderer/. 
sleep 20
kubectl apply -f ./orgx-orderer/. 
kubectl apply -f ./orgy-orderer/. 
kubectl apply -f ./orgz-orderer/. 