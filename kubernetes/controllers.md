# Controllers
- In robotics and automation, a control loop is non-terminating loop that regulates the state of a system
- Example
  - thermostat in a room
- When we set a temperature, we are telling the thermostat a desired state
- The actual room temperature is the current state
- The thermostat acts to bring the current state closer to the desired state, by turning the equipment on or off
- In kubernetes, controllers are control loops that watch the state of your cluster, then make or request changes where needed
- Each controller tries to move the current cluster state closer to the desired state
## Controller Pattern
- A controller tracks at least one kubernetes resource type
- These objects have a spec field that represents the desired state
- The controller(s) for that resource are responsible for making the current state come closer to that desired state
- The controller might do this himself by sending messages to the API server
## Control via API server
- The Job controller is an example of a kubernetes built-in controller
- Built-in controllers manage state by iteracting with the cluster API server
- Job is a kubernetes resource that runs a Pod, or perhaps several Pods, to carry out a task and then stop
- Once scheduled, Pod objects become part of the desired state for a kubelet
- When the job controller sees a new task it makes sure that,somewhere in your cluster, the kubelets on a set of Nodes are running the right number of Pods to get the work done
- The Job controller does not run any Pods or containers itself
- Instead, the Job controller tells the API server to create or remove Pods
- Other components in the control plane act on the new info (there are new Pods to schedule and run) and eventually the work is done
- After you create a new job, the desired state is for that job to be completed
- The job controller makes the current state for that job be nearer to your desired state: creting Pods that do the work you wanted for that job, so that job is closer to completion
- Controllers also update the objects that config them
- Example
  - once the work is done for a job, the job controller updates that job object to mark it finished
## Direct control
- In contrast with job, some controllers need to make changes to things outside of your cluster
- example
  - If you use a control loop to make sure there are enough Nodes in your cluster, then that controller needs something outside the current cluster to set up new nodes when needed
- Controllers that interact with external state find their desired state from the API server, then communicate directly with an external system to bring the current state closer in line
- There actually is a controller that horizontally scales the nodes in your cluster
- The important point here is that the controller makes some changes to bring about your desired state, and then reports the current state back to your cluster's API server
- Other control loops can observe that reported data and take their own actions
- In the thermostat example, if the room is very cold then a different controller might also turn on a frost protection heater
- With kubernetes clusters, the control plane indirectly works with IP address management tools, storage services, cloud provider APIs, and other services by extending kubernetes to implement that
## Desired versus current state
- Kubernetes takes a cloud-native view of systems, and is able to handle constant change
- Your cluster could be changing at any point as work happens and control loops automatically fix failures
- This means that, potentially, your cluster never reaches a stable state
- As long as the controllers for your cluster are running and able to make useful changes, it doesnt matter if the overall state is stable or not
## Design
- As tenet of its design, kubernetes uses lots of controllers that each manage a particular aspect of cluster state
- Most commonly, a particular control loop (controller) uses one kind of resource as its desired state, and has a different kind of resource that it manages to make that desired state happen
- Example
  - A controller for jobs tracks job objects (to discover new work) and Pod objects (to run the jobs, and then to see when the work is finished)
- In this case something else creates the jobs, whereas the job controller creates Pods
- Its useful to have simple controllers rather than one
- Monolithic set of control loops that are interlinked
- Controllers can fail, so kubernetes is designed to allow for that
- Note
  - There can be several controllers that create or update the same kind of object
  - Behind the scenes, kubernetes controllers make sure that they only pay attention to the resources linked to their controlling resource
  - example
    - You can have Deployments and Jobs
    - These both create Pods
    - The job controller does not delete the Pods that your deployment created, because there is information (labels) the controllers can use to tell those Pods apart
## Ways of running controllers
- Kubernetes comes with a set of built-in controllers that run inside the kube-controller-manager
- These built-in controllers provide important core behaviors
- The deployment controller and job controller are examples of controllers that come as part of kubernetes itself("built-in" controllers)
- Kubernetes lets you run a resilient control plane, so that if any of the built-in controllers were to fail, another part of that control plane will take over the work
- You can find controllers that run outside of the control plane, to extend kubernetes
- If you want, you can write a new controller yourself
- You can run your own controller as a set of Pods or externally to Kubernetes
- What fits best depends on what the controller does