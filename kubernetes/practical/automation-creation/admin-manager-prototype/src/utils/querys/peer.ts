export const CHAINCODE_PACKAGES_QUERY = (_service_name: string) => {
    return `
query{
    List_chaincodes_peer(service_name: "${_service_name}"){
      response
    }
}
`
}