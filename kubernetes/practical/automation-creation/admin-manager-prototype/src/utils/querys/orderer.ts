export const BLOCK_PACKAGES_QUERY = (_service_name: string) => {
    return `
    query{
        List_blocks_orderer(service_name:"${_service_name}"){
         response
       }
}
`
}