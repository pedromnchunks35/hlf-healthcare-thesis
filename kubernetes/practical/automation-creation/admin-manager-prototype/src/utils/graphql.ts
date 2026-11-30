import { ApolloClient, InMemoryCache, gql } from "@apollo/client";
export const client = new ApolloClient({
  uri: "http://machine-1:30012/graphql",
  cache: new InMemoryCache({ addTypename: false }),
});
export const COMPONENTS_QUERY = `
query{
    List_components{
      services
    }
}
`