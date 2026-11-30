# About cgroup v2
- On linux, control groups constrain resources that are allocated to processes
- The kubelet and the underlying container runtime need to interface with cgroups to enforce resource management for pods and containers which includes cpu/memory requests and limits for containerized workloads
- There are two versions of cgroups in linux:  cgroup v1 and cgroup v2
- cgroup v2 is the new generation of the cgroup API
## What is cgroup v2
- Feature from kubernetes v1.25[stable]
- cgroup v2 is the next version of Linux <u>cgroup</u>
- cgroup v2 provides unified control system with enhanced resource management capabilities
- cgroup v2 offers several improvements over cgroup v1, such as the following:
  - single unifies hierarchy design in API
  - Safer sub-tree delegation to containers
  - Newer features like Pressure Stall Information
  - Enhanced resource allocation management and isolation across multiple resources
    - Unified accounting for different types of memory allocations (network memory,kernel memory,etc..)
    - Accounting for non-immediate resource changes such as page cache write backs
- Some kubernetes features exclusively use cgroup v2 for enhanced resource management and isolation
- Example
  - the <u>MemoryQoS</u> features improves memory QoS and relies on cgroup v2 primitives
## Using cgroup v2
- The recommended way to use cgroup v2 is to use a Linux distribution that enables and uses cgroup v2 by default
## Requirements
- cgroup v2 has the following requirements:
  - OS distribution that enables cgroup v2
  - Linux Kernel version 5.8 or later
  - Container runtime supps cgroup v2
    - containerd v1.4 and later
    - cri-o v1.20 and later
  - The kubelet and the container runtime are config to use the systemd cgroup driver