# Images
- A container image represents binary data that encapsulates an app and all its software deps
- Container images are executable software bundles that can run standalone and that make very well defined assumptions about their runtime environment
- You typically create a container image of your app and push it to a registry before referring to it in a Pod
## Image Names
- Container images are usually given a name such as <u>pause</u>,<u>example/mycontainer</u>, or <u>kube-apiserver</u>
- Images can also include a registry hostname
- Example
  - fictional.registry.example/imagename
- Possibly a port number as well
- Example
  - fictional.registry.example:10443/imagename
- In case you dont specify a registry hostname, kubernetes assumes that you mean the Docker public registry
- After the image name part you can add a tag (in the same way you would when using with commands like <u>docker</u> or <u>podman</u>)
- Tags let you identify different versions of the same series of images
- Image tags consist of lowercase and uppercase letters,digits,underscores(_),periods(.) and dashes(-)
- There are additional rules about where you can place the separator characters (_,- and .)inside an image tag
- If you dont specify a tag, kubernetes assumes you mean the tag latest
## Updating images
- When you first create a Deployment,StatefulSet,Pod or other object that includes a Pod template, then by default the pull policy of all containers in that pod will be set to <u>IfNotPresent</u> if it is not explicitly specified
- This policy causes the kubelet to skip pulling an image if it already exists
## Image Pull Policy
- The <u>imagePullPolicy</u> for a container and the tag of the image affect when the kubelet attempts to pull (download) the specified image
- Here's a list of the values you can set for <u>imagePullPolicy</u> and the effects these values have:
    - IfNotPresent
      - The image is pulled only if it is not already present locally
    - Always
      - Every time the kubelet launches a container, the kubelet queries the container image registry to resolve the name to an image digest
      - If the kubelet has a container image with that exact digest cached locally, the kubelet uses its cached image
      - Otherwise, the kubelet pulls the image with the resolved digest, and uses that image to launch the container
    - Never
      - The kubelet does not try fetching the image
      - If the image is somehow already present locally, the kubelet attempts to start the container
      - Otherwise, startup fails
- The caching semantics of the underlying image provider make even <u>imagePullPolicy: Always</u> efficient, as long as the registry is relibly accessible
- Your container runtime can notice that the image layers already exist on the node so that they dont need to be downloaded again
- Note
  - You should avoid using the <u>:latest</u> tag when deploying containers in production as it is harder to track which version of the image is running and more difficult to roll back properly
  - Instead, specify a meaningful tag such as v1.42.0 and/or a digest
- To make sure the Pod always uses the same version of a container image, you can specify images digest
- Replace $<image-name>:<tag>$ with $<image-name>@<digest>$
- Example
  - image@sha256:45b23dee08af5e43a7fea6c4cf9c25ccf269ee113168c19722f87876677c5cb2
- When using image tags, if the image registry were to change the code that the tag on that image represents, you might end up with a mix of Pods running the old and new code
- An image digest uniquely identifies a specific version of the image, so kubernetes runs the same code every time it starts a container with that image name and digest specified
- Specifying an image by digest fixes the code that you run so that a change at the registry cannot lead to that mix of versions
- There are third-party admission controllers that mutate Pods (and pod templates) when they are created, so that the running workload is defined based on an image digest rather than a tag
- Tha might be useful if you want to make sure that all your workload is running the same code no matter what tag changes happen at the registry
## Default image pull policy
- When you (or a controller) submit a new Pod to the API server, your cluster sets the <u>imagePullPolicy</u> field when specific conditios are met:
  - If you omit the <u>imagePullPolicy</u> and you specify a digest for the container image, the <u>imagePullPolicy</u> is set to <u>IfNotPresent</u>
  - If you omit the <u>imagePullPolicy</u> and the tag for the container image is <u>:latest</u>,<u>imagePullPolicy</u> is set to <u>Always</u>
  - If you omit the <u>imagePullPolicy</u> field, and you dont specify the tag for the container image, <u>imagePullPolicy</u> is automatically set to <u>Always</u>
  - If you omit the <u>imagePullPolicy</u> field, and you specify the tag for the container image that isnt <u>:latest</u>, the <u>imagePullPolicy</u> is automatically set to <u>IfNotPresent</u>
- Note
  - The value of <u>imagePullPolicy</u> of the container is always set when the object is first created, and is not updated if the image's tag or digest later changes
  - For example, if you create a Deployment with an image whose tag is not <u>:latest</u> and later update that Deployment's image to a <u>:latest</u> tag, the <u>imagePullPolicy</u> field will not change to <u>Always</u>
  - You must manually change the pull policy of any object after its initial creation
## Require image pull
- If you would like to always force a pull, you can do one of the following:
  - Set the <u>imagePullPolicy</u> of the container to <u>Always</u>
  - Omit the <u>imagePullPolicy</u> and use <u>:latest</u> as the tag for the image to use; Kubernetes will set the policy to <u>Always</u> when you submit the Pod
  - Omit the <u>imagePullPolicy</u> and the tag for the image to use
  - Kubernetes will set the policy to <u>Always</u> when you submit the Pod
  - Enable the AlwaysPullImages admission controller
## ImagePullBackOff
- When a kubelet starts creating containers for a Pod using a container runtime, it might be possible the container is in Waiting state because of <u>ImagePullBackOff</u>
- The status <u>ImagePullBackOff</u> means that a container could not start because kubernetes could no pull a container image(for reasons such as invalid image name or pulling from private registry without <u>imagePullSecret</u>)
- The <u>BackOff</u> part indicates that Kubernetes will keep trying to pull the image, with an increasing back-off delay
- Kubernetes raises the delay between each attempt until it reaches a compiled-in limit, which is 300 secs (5 minutes)
## Serial and parallel image pulls
- By default, kubelet pulls images serially
- In other words, kubelet sends only one image pull request to the image service at a time
- Other image pull requests have to wait until the one being processed is completed
- Nodes make image pull decisions in isolation
- Even when you use serialized image pulls, two different nodes can pull same image in parallel
- If you would like to enable parallel image pulls, you can set the field <u>serializeImagePulls</u> to false in the kubelet config
- With <u>serializeImagePulls</u> set to false, image pull requests will be sent to the image service immediately, and multiple images will be pulled at the same time
- When enabling parallel image pulls, please make sure the image service of your container runtime can handle parallel image pulls
- The kubelet never pulls multiple images in parallel on behalf of one Pod
- Example
  - If you have a Pod that has an init container and an app container, the image pulls for the two containers will not be parallelized
  - However, if you have two Pods that use different images, the kubelet pulls the images in parallel on behalf of the two different Pods, when parallel image pulls is enabled
## Maximum parallel image pulls
- Feature from kubernetes v1.27
- When <u>serializeImagePulls</u> is set to false, the kubelet defaults no limit on the maximum number of images being pulled at the same time
- If you would like to limit the number of parallel image pulls, you can set the field <u>maxParallelImagePulls</u> in kubelet config
- With <u>maxParallelImagePulls</u> set to n, only n images can be pulled at the same time, and any image pull beyond n will have to wait until at least one ongoing image pull is complete
- Limiting the number parallel image pulls would prevent image pulling from consuming too much network bandwidth or disk I/O, when parallel image pulling is enabled
- You can set <u>maxParallelImagePulls</u> to a positive number that is greater than or equal to 1
- If you set <u>maxParallelImagePulls</u> to be greater than or equal to 2, you must set the <u>serializeImagePulls</u> to false
- The kubelet will fail to start with invalid <u>maxParallelImagePulls</u> settings
## Multi-architecture images with image indexes
- As well as providing binary images, a container registry can also serve a container image index
- This index can point to multiple <u>image manifests</u> for a architecture specific versions of a container
- The idea is that you can have a name or a image (ex: pause,example/mycontainer,kube-apiserver) and allow different systems to fetch the right binary image for the machine architecture they are using
- Kubernetes itself typically names container images with a suffix <u>-$(ARCH)</u>
- For backward compability, please generate the older images with suffixes
- The idea is to generate say <u>pause</u> image which has the manifest for all the arch(es) and say <u>pause-amd64</u> which is backwards compatible for older configurations or YAML files which may have hard coded the images with suffixes
## Using a private registry
- Private registries may require keys to read images from them
- Credentials can be provided several ways:
  - Configuring Nodes to Authenticate to a Private Registry
    - all pods can read any configured private registries
    - requires node configuration by cluster administrator
  - Kubelet Credential Provider to dynamically fetch credentials for private registries
    - Kubelet can be configured to use credential provider exec plugin for the respective private registry
  - Pre-pulled images
    - all pods can use any images cached on a node
    - require root access to all nodes to set up
  - Specifying ImagePullSecrets on a Pod
    - only pods which provide own keys can access the private registry
  - Vendor-specific or local extensions
    - If you're using a custom node config, you (or your cloud provider) can implement your mechanism for authenticating the node to the container registry
## Configuring nodes to authenticate to a private registry
- Specific instructions for setting credentials depends on the container runtime and registry you chose to use
- You should refer to your solution's documentation for the most accurate information
- For an example of configuring a private container image registry, we can check it in a task
- That example uses a private registry in Docker Hub
## Kubelet credential provider for authenticated image pulls
- Note
  - This approach is especially suitable when kubelet need to fetch registry credentials dynamically
  - Most commonly used for registries provided by cloud providers where auth tokens are short-lived
- You can config the kubelet to invoke a plugin binary to dynamically fetch registry credentials for a container image
- This is the most robust and versatile way to fetch credentials for private registries, but also requires kubelet-level config to enable it
- There is a section that handles this
## Interpretation of config.json
- The interpretation of <u>config.json</u> varies between the original docker implementation and the Kubernetes interpretation
- In docker, the <u>auths</u> keys can only specify root URLs
- In kubernetes it allows glob URLS as well as prefix-matched paths
- The only limitation is that global patterns (*) have to include the dot (.) for each subdomain
- The amount of matched subdomains has to be equal to the amount of glob patterns (*.)
- example
  - <u>*.kubernetes.io</u> will not match <u>kubernetes.io</u>, but <u>abc.kubernetes.io</u>
  - <u>*.*.kubernetes.io</u> will not match <u>abc.kubernetes.io</u>, but <u>abc.def.kubernetes.io</u>
  - <u>prefix.*.io</u> will match <u>prefix.kubernetes.io</u>
  - <u>*-good.kubernetes.io</u> will match <u>prefix-good.kubernetes.io</u>
- This means that a <u>config.json</u> like this is valid:
  ```
    {
    "auths": {
        "my-registry.io/images": { "auth": "…" },
        "*.my-registry.io/images": { "auth": "…" }
    }
    }
  ```
- Image pull operations would now pass the credentials to the CRI container runtime for every valid pattern
- Example of image names that would fit for the example above
  - my-registry.io/images
  - sub.my-registry.io/images/my-image
- But not:
  - a.sub.my-registry.io
- The kubelet performs image pulls sequentially for every found credential
- This means, that multiple entries in <u>config.json</u> for different paths are possible,too:
  ```
    {
    "auths": {
        "my-registry.io/images": {
            "auth": "…"
        },
        "my-registry.io/images/subpath": {
            "auth": "…"
        }
    }
    }
  ```
- If now a container specifies an image <u>my-registry.io/images/subpath/my-image</u> to be pulled
- Then the kubelet will try to download them from both authentication sources if one of them fails
## Pre-pulled images
- Note
  - This approach is suitable if you can control node config
  - It will not work reliably if your cloud provider manages nodes and replaces them automatically
- By default, the kubelet tries to pull each image from the specified registry
- However if the <u>imagePullPolicy</u> property container is set to <u>IfNotPresent</u> or <u>Never</u>, then a local image is used (preferentially or exclusively,respectively)
- If you want to rely on pre-pulled images as a substitute for registry authentication, you must ensure all nodes in the cluster have the same pre-pulled images as a substitute for registry authentication, you must ensure all nodes in the cluster have the same pre-pulled images
- This can be used to preload certain images for speed or as alternative to authenticating to a private registry
- All pods will have read access to any pre-pulled images
## Specifying imagePullSecrets on a Pod
- Note
  - This is the recommended approach to run containers based on images in private registries
- Kubernetes supports specifying container image registry keys on a Pod
- <u>imagePullSecrets</u> must all be in the same namespace as the Pod
- The referenced secrets must be of type <u>kubernetes.io/dockercfg</u> or <u>kubernetes.io/dockerconfigjson</u>
## Creating a Secret with a Docker config
- You need to know the username, registry password and client email address for authenticating to the registry, as well as its hostname
- Run the following command, substituting the appropriate uppercase values:
  ```
    kubectl create secret docker-registry <name> \
    --docker-server=DOCKER_REGISTRY_SERVER \
    --docker-username=DOCKER_USER \
    --docker-password=DOCKER_PASSWORD \
    --docker-email=DOCKER_EMAIL
  ```
- If you already have a Docker credentials file then, rather than using the above command, you can import the credentials file as a kubernetes Secrets
- Create a Secret based on existing Docker credentials explains how to set this up
- This is particularly useful if you are multiple private container registries, as <u>kubectl create secret docker-registry</u> creates a Secret that only works with a single private registry
- Note
  - Pods can only reference image pull secrets in their own namespace, so this process needs to be done one time per namespace
## Referring to an imagePullSecrets on a Pod
- Now, you can create pods which reference that secret by adding an <u>imagePullSecrets</u> section to a Pod definition
- Each item in the <u>imagePullSecrets</u> array can only reference a Secret in the same namespace
- Example
  ```
    cat <<EOF> pod.yaml
    apiVersion: v1
    kind: Pod
    metadata:
      name: foo
      namespace: awesomeapps
    spec:
      containers:
        - name: foo
          image: janedoe/awesomeapp:v1
      imagePullSecrets:
        - name: myregistrykey
    EOF
    cat <<EOF >> ./kustomization.yaml
    resources:
    - pod.yaml
    EOF
  ```
- This needs to be done for each pod that is using a private registry
- However, setting of this field can be automated by setting the imagePullSecrets in a <u>ServiceAccount</u> resource
- Check Add ImagePullSecrets to a Service Account for detailed instructions
- You can use this in conjunction with a per-node <u>.docker/config.json</u>
- The credentials will be merged
## Use Cases
- There are a number of solutions for configuring private registries
- Here are some common use cases and suggested solutions
1. Cluster running only non-proprietary (open source) images. No need to hide images.
    - Use public images from a public registry
      - No configuration required
      - Some cloud providers automatically cache or mirror public images, which improves availability and reduces the time to pull images
2. Cluster running some proprietary images which should be hidden to those outside the company, but visible to all cluster users.
    - Use hosted private registry
      - Manual config may be required on the nodes that need to access to private registry
    - Or, run an internal private registry behind your firewall with open read access
      - No kubernetes config is required
    - Use a hosted container image registry service that controls image access
      - It will work better with cluster autoscaling and manual node config
    - Or, on a cluster where changing the node config is inconvenient, use <u>imagePullSecrets</u>
3. Cluster with proprietary images, a few of which require stricter access control
    - Ensure AlwaysPullImages admission controller is active. Otherwise, all Pods potentially have access to all images.
    - Move sensitive data into a "Secret" resource, instead of packaging it in a image.
4. A multi-tenant cluster where each tenant needs own private registry
   - Ensure AlwaysPullImages admission controller is active. Otherwise, all Pods potentially have access to all images.
   - Run a private registry with authorization required
   - Generate registry credential for each tenant, put into secret, and populate secret to each tenant namespace
   - The tenant adds that secret to imagePullSecrets of each namespace
- In case we need multiple registry's, we just need to add a secret for each of those
## Legacy built-in kubelet credential provider
- In older versions of kubernetes, the kublet had a direct integration with cloud provider credentials
- This gave it the ability to dynamically fetch credentials for image registries
- There were three built-in implementations of the kubelet credential provider integration:
  - ACR(Azure Container Registry)
  - ECR(Elastic Container Registry)
  - GCR(Google Container Registry)