
kubectl annotate  kubernetes.io/change-request="Initial deployment/k8s-demo app=k8s-demo:1"

for i in {2..8}; do
  kubectl set image deployment/k8s-demo app=k8s-demo:$i
  kubectl set env   deployment/k8s-demo APP_VERSION=k8s-demo:$i
  kubectl annotate  kubernetes.io/change-request="Updated to deployment/k8s-demo app=k8s-demo:$i"
  sleep 20
done


