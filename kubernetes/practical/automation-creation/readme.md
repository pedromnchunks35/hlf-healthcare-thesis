# Explained
- This section is a section for creating automation in terms of creating the network and also interact with the network in a secure manner
- To achieve this we will have a single point of failure built with graphql that will communicate inside of the cluster with all of the components by grpc
- This way we create a isolation layer on the architecture
![Automation network represenation](../../../assets/automation-diagram.drawio.png)
- In this diagram we can see how the automation of the network will work
- We will have a multi client that issues all the component commands by adm instruction
- All the components will have a grpc service running by side that will receive the commands and issue them in the component volume
- With this we can make the management of a organization network easier because we can issue the commands on a single point as we were inside of the container issuing those commands which also makes the network more secure in a certain way because we will make sure that we can only interact with adm function inside of the component to isolate it
- Also we should understand that because the organization is ours and we just have more components to offer more realibility we need a way to when creating a new channel passing the block in a easy way to each component and this makes it easier because we have a command to send a block to every orderer of the cluster and the same applies for the chaincode
- All of this will be executed in a administrator interface.. we will leave here the images of the prototype just for ilustration
![peer admin manager](../../../assets/peer-manager-prototype-page.png)
![orderer admin manager](../../../assets/orderer-admin-manager.png)