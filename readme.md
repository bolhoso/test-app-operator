# Building a Kubernetes Operator | A Practical Guide

Forked from https://github.com/jim-junior/crane-operator/blob/main/readme.md

Running:
* Run minikube and set the minikube context in your ~/.kube/config
* Create the CRD in minikube
```
kc apply -f yaml/crds/lucasapp.yaml
```

* Run the app
```
go run main.go
```

* Apply the CR to create a custom app
```
kubectl apply -f yaml/example/
```
