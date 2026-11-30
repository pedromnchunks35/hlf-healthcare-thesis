import { gql } from "@apollo/client"
import { CREATE_BLOCKS_ORDERER_MUTATION } from "../utils/mutations/orderer"
import { bytesToBase64, createDelayFunc, readFileBytes } from "../utils/utils"
import { client } from "../utils/graphql";
type Props = {
    setMessage: (_message: string) => void
    fetchPackages: (_comp: string) => void
    file: any
}
export const MenuChannelName: React.FunctionComponent<Props> = ({ setMessage, file, fetchPackages }) => {
    const hideMenu = () => {
        let loading: HTMLElement = document.getElementById("loading") as HTMLElement
        let menu_channel_name: HTMLElement = document.getElementById("menu-channel-name") as HTMLElement
        loading.classList.add("hidden")
        menu_channel_name.classList.add("hidden")
    }
    const submit = async () => {
        let channel_name_input: HTMLInputElement = document.getElementById("channel-name-input") as HTMLInputElement
        let value: string = channel_name_input.value
        if (value === "") {
            setMessage("Valid channel name not provided")
            hideMenu()
        } else {
            let fileBytes: any = await readFileBytes(file[0])
            let base64String: any = bytesToBase64(fileBytes)
            let selected_service: HTMLSelectElement = document.getElementById("component-value") as HTMLSelectElement
            let mut: any = gql`${CREATE_BLOCKS_ORDERER_MUTATION(file[0].name, value, selected_service.value, base64String)}`
            return await client.mutate({ mutation: mut, fetchPolicy: 'no-cache' })
                .then(async (result: any) => {
                    setMessage(result.data.Create_blocks_orderer.response.message)
                    hideMenu()
                    await createDelayFunc(5, () => fetchPackages(""))
                })
                .catch((err: any) => {
                    setMessage("Error creating the block: " + err)
                    hideMenu()
                })
        }
    }
    return (
        <div id="menu-channel-name" className="bg-black w-2/5 h-2/5 hidden rounded-lg absolute inset-x-auto inset-y-1/4 z-50">
            <div className="flex p-2 gap-1">
                <div onClick={hideMenu} className="">
                    <span className="bg-red-500 cursor-pointer inline-block center w-3 h-3 rounded-full"></span>
                </div>
                <div className="circle">
                    <span className="bg-orange-500 inline-block center w-3 h-3 rounded-full"></span>
                </div>
                <div className="circle">
                    <span className="bg-indigo-500 box inline-block center w-3 h-3 rounded-full"></span>
                </div>
            </div>
            <div className="flex flex-col justify-center items-center">
                <h1 className="text-2xl text-white font-bold">Channel Name</h1>
                <input type="text" className="w-4/5 bg-white m-6 p-3 text-base font-semibold outline-0" placeholder="TYPE THE CHANNEL NAME" id="channel-name-input" />
                <input onClick={submit} type="button" value="Submit" className="m-6 cursor-pointer bg-blue-500 p-4 pl-20 pr-20 rounded-lg text-white font-semibold hover:bg-blue-800 transition-colors" />
            </div>
        </div>
    )
}