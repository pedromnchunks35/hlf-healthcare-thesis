export const SEND_CHAINCODE_PEER_MUTATION = (__file_name: string, _service_name: string, file: string) => {
  return `
    mutation{
        Send_chaincode_peer(
          file_name: "${__file_name}",
          service_name: "${_service_name}",
          file: "${file}"
        ){
          response{
            message
            status
          }
        }
      }
    `
}
export const REMOVE_CHAINCODES_PEER_MUTATION = (_service_name: string, _chaincodes_name: string) => {
  return `
  mutation{
    Remove_chaincodes_peer(
      service_name: "${_service_name}",
      chaincodes_name: ["${_chaincodes_name}"]
    ){
      response{
        message
        status
      }
    }
  }
  `
}
export const EXEC_COMMAND_PEER_MUTATION = (_service_name: string, _args: string) => {
  return `
  mutation{
    Exec_admin_command_peer(
      service_name:"${_service_name}",
    arguments: ${_args}
    ){
      response{
        message
        status
      }
    }
  }
  `
}