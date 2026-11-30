# Container Lifecycle Hooks
- This page describes how kubelet managed containers can use the container lifecycle hook framework to run code triggered by events during their management lifecycle
- Analogous to many programming language frameworks that have component lifecycle hooks, such as Angular, Kubernetes provides Containers with lifecycle hooks
- The hooks enable Containers to be aware of events in their management lifecycle and run code implemented in a handler when the corresponding lifecycle hook is executed
## Container hooks
- There are two hooks that are exposed to Containers:
  - PostStart
    - This hook is executed immediately after a container is created
    - However, there is no guarantee that the hook will execute before the container ENTRYPOINT
    - No parameteres are passed to the handler
  - PreStop
    - The hook is called immediately before a container is terminated due to an API request or management event such as liveness/startup probe failure, preemption, resource contention and others
    - A call to the <u>PreStop</u> hook fails if the container is already in a terminated or completed state and the hook must complete before the TERM signal to stop the container can be sent
    - The Pod's termination grace period countdown begins before the <u>PreStop</u> hook is executed, this means that regardless of the outcome of the handler, the container will eventually terminate within the POds termination grace period
    - No parameters are passed to the handler
## Hook handler implementations
- Containers can access a hook by implementating and registering a handler for that hook
- There are two types of hook handlers that can be implemented:
  - Exec
    - Executes a specific command, such as <u>pre-stop.sh</u>, inside the cgroups and namespaces of the container
    - Resources are consumed by the command are counter against the container
  - Http
    - Executes an HTTP request against a specific endpoins of the container
## Hook Handler Execution
- When a container lifecycle management hook is called, the kubernetes management system executes the handler according to the hook action
- <u>httpGet</u> and <u>tcpSocket</u> are executed by the kubelet process, and <u>exec</u> is executed in the container
- Hook handler calls are synchronous within the context of the Pod containing the Container
- This means that for a <u>PostStart</u> hook, the Container ENTRYPOINT and hook fire asynchronously
- However, if the hook takes too long to run or hangs, the Container cannot reach a <u>running</u> state
- <u>PreStop</u> hooks are not executed asynchronously from the signal to stop the Container
- The hook must complete its execution before the TERM signal can be sent
- If a <u>PreStop</u> hook hangs during execution, the Pod's phase will be <u>Terminating</u> and remain there until the Pod is killed after its <u>terminationGracePeriodSeconds</u> expires
- This grace period applies to the total time it takes for both the <u>PreStop</u> hook to execute and for the Container to stop normally
- If, for example, <u>terminationGracePeriodSeconds</u> is 60, and the hook takes 55 seconds to complete, and the Container takes 10 seconds to stop normally after receiving the signal, then the Container will be killed before it can stop normally, since <u>terminationGracePeriodSeconds</u> is less than the total time (55+10) it takes for these two things to happen
- If either a <u>PostStart</u> or <u>PreStop</u>  hook fails, it kills the Container
- Users should make their hook handlers as lightweight as possible
- There are cases,however, when long running commands make sense, such as when saving state prior stopping a container
## Hook delivery guarantees
- Hook delivery is intended to be at least once, which means that a hook may be called multiple times for any given event, such as for <u>PostStart</u> or <u>PreStop</u>
- It is up to the hook implementation to handle this correctly
- Generally, only single deliveries are made
- If, for example, an HTTP hook receiver is down and is unable to take traffic,there is no attempt to resend
- In some rare cases, however, double delivery may occur
- For isntance, if a kubelet restarts in the middle of a sending a hook, the hook might be resent after the kubelet comes back up
## Debugging hook handlers
- The logs for hook handler are not exposed in Pod events
- If a handler fails for some reason, it broadcasts an event
- For <u>PostStart</u>, this is the <u>FailedPostStartHook</u> event, and for <u>PreStop</u>, this is the <u>FailedPreStopHook</u> event
- To generate a failed <u>FailedPostStartHook</u> event yourself, modify the lifecycle-event.yaml file to change the postStart command to "badcommand" and apply it
- Here is some example output of the resulting event you see from running <u>kubectl describe pod lifecycle-demo</u>
  ```
    Events:
    Type     Reason               Age              From               Message
    ----     ------               ----             ----               -------
    Normal   Scheduled            7s               default-scheduler  Successfully assigned default/lifecycle-demo to ip-XXX-XXX-XX-XX.us-east-2...
    Normal   Pulled               6s               kubelet            Successfully pulled image "nginx" in 229.604315ms
    Normal   Pulling              4s (x2 over 6s)  kubelet            Pulling image "nginx"
    Normal   Created              4s (x2 over 5s)  kubelet            Created container lifecycle-demo-container
    Normal   Started              4s (x2 over 5s)  kubelet            Started container lifecycle-demo-container
    Warning  FailedPostStartHook  4s (x2 over 5s)  kubelet            Exec lifecycle hook ([badcommand]) for Container "lifecycle-demo-container" in Pod "lifecycle-demo_default(30229739-9651-4e5a-9a32-a8f1688862db)" failed - error: command 'badcommand' exited with 126: , message: "OCI runtime exec failed: exec failed: container_linux.go:380: starting container process caused: exec: \"badcommand\": executable file not found in $PATH: unknown\r\n"
    Normal   Killing              4s (x2 over 5s)  kubelet            FailedPostStartHook
    Normal   Pulled               4s               kubelet            Successfully pulled image "nginx" in 215.66395ms
    Warning  BackOff              2s (x2 over 3s)  kubelet            Back-off restarting failed container
  ```