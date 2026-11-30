# Volumes
- Mechanism created to prevent the losing of data over containers crashing and also to help containers share the same point of data
- Kubernetes supports many types of volumes and can use more than one type simultaneously
- Persistent volumes are permanent but ephemeral volumes dissapear when the pod that uses it ceases to exist
- To specify volumes for the pod we use the .spec.volumes in conjunction to .spec.containers[*].volumeMounts