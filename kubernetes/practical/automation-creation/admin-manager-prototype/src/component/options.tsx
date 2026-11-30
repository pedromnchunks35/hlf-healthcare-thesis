import { useState } from "react"
import { bytesToBase64, createDelayFunc, readFileBytes } from "../utils/utils"
import { client } from "../utils/graphql"
import { gql } from "@apollo/client";
import { EXEC_COMMAND_PEER_MUTATION, REMOVE_CHAINCODES_PEER_MUTATION, SEND_CHAINCODE_PEER_MUTATION } from "../utils/mutations/peer";
import { EXEC_COMMAND_ORDERER_MUTATION, REMOVE_BLOCKS_ORDERER_MUTATION, SEND_BLOCKS_ORDERER_MUTATION } from "../utils/mutations/orderer";
type Props = {
    setMenu: (_menu: Number) => void
    menu: Number
    components: string[]
    packages: string[]
    fetchPackages: (_comp: string) => void
    setMessage: (_message: string) => void
    file: any
    setFile: any
}
export const OptionsMenu: React.FunctionComponent<Props> = ({ menu, setMenu, components, packages, fetchPackages, setMessage, file, setFile }) => {
    const showMenuForChannelName = async () => {
        let loading: HTMLElement = document.getElementById("loading") as HTMLElement
        let menu_channel_name: HTMLElement = document.getElementById("menu-channel-name") as HTMLElement
        loading.classList.remove("hidden")
        menu_channel_name.classList.remove("hidden")
    }
    const sendToAll = () => {
        let package_selector: HTMLSelectElement = document.getElementById("package-select") as HTMLSelectElement
        let value_package: string = package_selector.value
        let selected_service: HTMLSelectElement = document.getElementById("component-value") as HTMLSelectElement
        let value_service: string = selected_service.value as string
        if (value_service) {
            if (value_package) {
                let query: any = gql`${SEND_BLOCKS_ORDERER_MUTATION(value_package, value_service)}`
                return client.mutate({
                    mutation: query
                })
                    .then((result: any) => {
                        setMessage(result.data.Send_blocks_orderer.confirmation.message)
                    })
                    .catch((err: any) => {
                        setMessage("Error sending the block to all the orderers " + err)
                    })
            } else {
                setMessage("Please select a block to send")
            }
        } else {
            setMessage("Please select a service to send the block to all the orderers")
        }
    }
    const submitCommand = () => {
        let command_input: HTMLInputElement = document.getElementById("commands-input") as HTMLInputElement
        let selected_service: HTMLSelectElement = document.getElementById("component-value") as HTMLSelectElement
        let array_of_command: string[] = command_input.value.split(" ")
        if (array_of_command.length != 0) {
            let array_string: string = JSON.stringify(array_of_command)
            if (menu == 1) {
                let query: any = gql`${EXEC_COMMAND_PEER_MUTATION(selected_service.value, array_string)}`
                return client.mutate({
                    mutation: query
                })
                    .then((result: any) => {
                        setMessage(result.data.Exec_admin_command_peer.response.message)
                    })
                    .catch((error: any) => {
                        setMessage("Error executing the peer command " + error)
                    })
            } else {
                let query: any = gql`${EXEC_COMMAND_ORDERER_MUTATION(selected_service.value, array_string)}`
                return client.mutate({
                    mutation: query
                })
                    .then((result: any) => {
                        setMessage(result.data.Exec_admin_command_orderer.response)
                    })
                    .catch((error: any) => {
                        setMessage("Error executing the orderer command " + error)
                    })
            }
        } else {
            setMessage("Please insert some command")
        }
    }
    const remove = () => {
        let package_selector: HTMLSelectElement = document.getElementById("package-select") as HTMLSelectElement
        let value: string = package_selector.value
        if (value) {
            if (menu == 1) {
                let selected_service: HTMLSelectElement = document.getElementById("component-value") as HTMLSelectElement
                let query: any = gql`${REMOVE_CHAINCODES_PEER_MUTATION(selected_service.value, value)}`
                return client.mutate({
                    mutation: query
                }).then(async (result: any) => {
                    setMessage(result.data.Remove_chaincodes_peer.response.message)
                    await createDelayFunc(5, () => fetchPackages(""))
                })
                    .catch((err: any) => {
                        setMessage("Error trying to remove a chaincode " + err)
                    })
            } else {
                let selected_service: HTMLSelectElement = document.getElementById("component-value") as HTMLSelectElement
                let query: any = gql`${REMOVE_BLOCKS_ORDERER_MUTATION(value, selected_service.value)}`
                return client.mutate({
                    mutation: query
                }).then(async (result: any) => {
                    setMessage(result.data.Remove_blocks_orderer.confirmation.message)
                    await createDelayFunc(5, () => fetchPackages(""))
                })
                    .catch((err: any) => {
                        setMessage("Error trying to remove a chaincode " + err)
                    })
            }
        } else {
            setMessage("Please select a package")
        }
    }
    const uploadAbstraction = () => {
        if (menu == 1) {
            createDelayFunc(5, () => upload())
        } else {
            upload()
        }
    }
    const upload = async () => {
        if (file) {
            if (menu == 1) {
                if (file[0].type === "application/gzip") {
                    if (!(file[0].size > 1048576)) {
                        let fileBytes: any = await readFileBytes(file[0])
                        let base64String: any = bytesToBase64(fileBytes)
                        let selected_service: HTMLSelectElement = document.getElementById("component-value") as HTMLSelectElement
                        let query: any = gql`${SEND_CHAINCODE_PEER_MUTATION(file[0].name, selected_service.value, base64String)}`
                        return client.mutate({
                            mutation: query
                        })
                            .then(async (result: any) => {
                                setMessage(result.data.Send_chaincode_peer.response.message)
                                await createDelayFunc(5, () => fetchPackages(""))
                            })
                            .catch((err: any) => {
                                setMessage("Error sending the chaincode " + err)
                            })
                    } else {
                        setMessage("Maximum size of the file should be 1MB, this chaincode is of type external")
                    }
                } else {
                    setMessage("Chaincode files should be of type gzip")
                }
            } else {
                if (file[0].type === "application/yaml") {
                    if (!(file[0].size > 1048576)) {
                        showMenuForChannelName()
                    } else {
                        setMessage("Maximum size of the file should be 1MB, yaml files should not be that much bigger")
                    }
                } else {
                    setMessage("The file should be of type yaml")
                }
            }
        } else {
            setMessage("Please upload a file first")
        }
    }
    return (
        <div className="input__container h-full w-5/12 flex flex-col items-center">
            <div className="flex flex-col w-full">
                <h1 className="text-white text-2xl">Network Components</h1>
                <div className="relative group rounded-lg w-full bg-neutral-700 overflow-hidden before:absolute before:w-12 before:h-12 before:content[''] before:right-0 before:bg-violet-500 before:rounded-full before:blur-lg before:[box-shadow:-60px_20px_10px_10px_#F9B0B9]">
                    <svg y="0" xmlns="http://www.w3.org/2000/svg" x="0" width="100" viewBox="0 0 100 100" preserveAspectRatio="xMidYMid meet" height="100" className="w-8 h-8 absolute right-0 -rotate-45 stroke-pink-300 top-1.5 group-hover:rotate-0 duration-300">
                        <path stroke-width="4" stroke-linejoin="round" stroke-linecap="round" fill="none" d="M60.7,53.6,50,64.3m0,0L39.3,53.6M50,64.3V35.7m0,46.4A32.1,32.1,0,1,1,82.1,50,32.1,32.1,0,0,1,50,82.1Z" className="svg-stroke-primary"></path>
                    </svg>
                    <select onChange={() => { createDelayFunc(5, () => fetchPackages("")) }} id="component-value" className="appearance-none hover:placeholder-shown:bg-emerald-500 relative text-pink-400 bg-transparent ring-0 outline-none border border-neutral-500 text-neutral-900 placeholder-violet-700 text-sm font-bold rounded-lg focus:ring-violet-500 focus:border-violet-500 block w-full p-2.5">
                        {components.map((comp) => {
                            return (
                                <option value={comp} className="bg-neutral-800">{comp}</option>
                            )
                        })}
                    </select>
                </div>
            </div>
            <div className="m-5 w-full flex flex-col">
                <div className="w-full">
                    <h1 className="text-white text-2xl">{menu == 1 ? "Upload Chaincode" : "Upload configtx.yaml"}</h1>
                    <div className="w-full flex flex-row items-end">
                        <input onChange={(e: any) => { setFile(e.target.files) }} className="cursor-pointer flex w-full rounded-md border border-blue-300 border-input bg-white text-sm text-gray-400 file:border-0 file:bg-blue-600 file:text-white file:text-sm file:font-medium" type="file" id="file-upload" />
                        <input onClick={uploadAbstraction} type="button" value="Submit" className="cursor-pointer bg-blue-500 pl-5 pr-5 rounded-tr-lg rounded-br-lg text-white font-semibold hover:bg-blue-800 transition-colors" />
                    </div>
                </div>
            </div>
            <div className="w-full flex flex-row items-end">
                <div className="flex flex-col w-full">
                    <h1 className="text-white text-2xl">{menu == 1 ? "Chaincode" : "Blocks"} Packages</h1>
                    <div className="relative group rounded-lg w-full bg-neutral-700 overflow-hidden before:absolute before:w-12 before:h-12 before:content[''] before:right-0 before:bg-violet-500 before:rounded-full before:blur-lg before:[box-shadow:-60px_20px_10px_10px_#F9B0B9]">
                        <svg y="0" xmlns="http://www.w3.org/2000/svg" x="0" width="100" viewBox="0 0 100 100" preserveAspectRatio="xMidYMid meet" height="100" className="w-8 h-8 absolute right-0 -rotate-45 stroke-pink-300 top-1.5 group-hover:rotate-0 duration-300">
                            <path stroke-width="4" stroke-linejoin="round" stroke-linecap="round" fill="none" d="M60.7,53.6,50,64.3m0,0L39.3,53.6M50,64.3V35.7m0,46.4A32.1,32.1,0,1,1,82.1,50,32.1,32.1,0,0,1,50,82.1Z" className="svg-stroke-primary"></path>
                        </svg>
                        <select id="package-select" className="appearance-none hover:placeholder-shown:bg-emerald-500 relative text-pink-400 bg-transparent ring-0 outline-none border border-neutral-500 text-neutral-900 placeholder-violet-700 text-sm font-bold rounded-lg focus:ring-violet-500 focus:border-violet-500 block w-full p-2.5">
                            {packages.map(pack => {
                                return (
                                    <option value={pack} className="bg-neutral-800">{pack}</option>
                                )
                            })}
                        </select>
                    </div>
                </div>
                <input onClick={remove} type="button" value="Remove" className="h-3/5 cursor-pointer bg-blue-500 pl-5 pr-5 text-white font-semibold hover:bg-blue-800 transition-colors" />
                {menu == 2 ?
                    (
                        <input onClick={sendToAll} type="button" value="Send to all" className="h-3/5 cursor-pointer bg-blue-500 pl-5 pr-5 rounded-tr-lg rounded-br-lg text-white font-semibold hover:bg-blue-800 transition-colors" />)
                    :
                    (<div>

                    </div>)
                }
            </div>
            <div className="w-full">
                <div className="flex flex-col w-full justify-center">
                    <h1 className="text-2xl text-white">Commands</h1>
                    <div className="rounded-lg bg-gray-200 p-5 w-full">
                        <div className="flex w-full">
                            <input type="button" value={menu == 1 ? "peer..." : "osnadmin..."} className="bg-blue-500 p-2 rounded-tr-lg rounded-br-lg text-white font-semibold hover:bg-blue-800 transition-colors" />
                            <input type="text" className="w-full bg-white pl-2 text-base font-semibold outline-0" placeholder="Insert here the command" id="commands-input" />
                            <input onClick={submitCommand} type="button" value="Submit" className="cursor-pointer bg-blue-500 p-2 rounded-tr-lg rounded-br-lg text-white font-semibold hover:bg-blue-800 transition-colors" />
                        </div>
                    </div>
                </div>
            </div>
            <div>
            </div>
        </div>
    );
}