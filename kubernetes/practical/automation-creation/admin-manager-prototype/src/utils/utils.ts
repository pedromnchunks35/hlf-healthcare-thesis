import { ApolloClient, InMemoryCache, gql } from "@apollo/client";
export const client = new ApolloClient({
  uri: "http://192.168.1.87:8080/graphql",
  cache: new InMemoryCache({ addTypename: false }),
});

export const createDelayFunc = (_time_in_secounds: number, _function: any) => {
  return new Promise((resolve, reject) => {
    let loading: HTMLElement = document.getElementById("loading") as HTMLElement
    let loading2: HTMLElement = document.getElementById("loading2") as HTMLElement
    loading.classList.remove("hidden")
    loading2.classList.remove("hidden")
    resolve(_function())
    setTimeout(() => {
      loading.classList.add("hidden")
      loading2.classList.add("hidden")
    }, _time_in_secounds * 1000)
  })
}
export const readFileBytes = (_file: any): any => {
  return new Promise((resolve, reject) => {
    const reader: FileReader = new FileReader();

    reader.onload = (e: any) => {
      if (e.target && e.target.result) {
        const fileBytes = new Uint8Array(e.target.result as ArrayBuffer);
        resolve(fileBytes);
      } else {
        reject(new Error("Failed to read file bytes"));
      }
    };

    reader.onerror = (e) => {
      reject(new Error("Error reading file"));
    };

    reader.readAsArrayBuffer(_file);
  });
}

export const bytesToBase64 = (_bytes: any): string => {
  const binaryString = String.fromCharCode.apply(null, _bytes)
  return btoa(binaryString)
}