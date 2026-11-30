export const CREATE_BLOCKS_ORDERER_MUTATION = (_file_name: string, _channel_name: string, _service_name: string, _file: string) => {
  return `
    mutation{
        Create_blocks_orderer(
          file_name: "${_file_name}",
          channel_name: "${_channel_name}",
          service_name: "${_service_name}",
          file: "${_file}"
        ){
              response{
              message
              status
            }
        }
      }`
}
export const REMOVE_BLOCKS_ORDERER_MUTATION = (_block_name: string, _service_name: string) => {
  return `
  mutation{
    Remove_blocks_orderer(
      block_names: ["${_block_name}"],
      service_name: "${_service_name}"
    ){
      confirmation{
        message
        status
      }
    }
  }
  `
}
export const EXEC_COMMAND_ORDERER_MUTATION = (_service_name: string, _args: string) => {
  return `
  mutation{
    Exec_admin_command_orderer(
      service_name:"${_service_name}",
    arguments: ${_args}
    ){
      response
    }
  }
  `
}
export const SEND_BLOCKS_ORDERER_MUTATION = (_block_name: string, _service_name: string) => {
  return `
  mutation{
    Send_blocks_orderer(
      block_name: "${_block_name}",
      service_name: "${_service_name}"
    ){
      confirmation{
        message
        status
      }
    }
  }
  `
}