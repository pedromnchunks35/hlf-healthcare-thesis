import React, { useEffect, useState } from 'react';
import './App.css';
import { Btc } from './component/btc';
import { OptionsMenu } from './component/options';
import { createDelayFunc } from './utils/utils';
import { gql, useQuery } from "@apollo/client";
import { COMPONENTS_QUERY, client } from './utils/graphql';
import { CHAINCODE_PACKAGES_QUERY } from './utils/querys/peer';
import { BLOCK_PACKAGES_QUERY } from './utils/querys/orderer';
import { MenuChannelName } from './component/menu-channel-name';
const App = () => {
  const [currentMenu, setMenu] = useState<Number>(0)
  const [components, setComponents] = useState<string[]>([])
  const [message, setMessage] = useState<string>("")
  const [packages, setPackages] = useState<string[]>([])
  const [file, setFile] = useState<any>(undefined);
  const fetchPackages = async (_comp: string) => {
    return new Promise(async (resolve, error) => {
      let selected_service: HTMLSelectElement = document.getElementById("component-value") as HTMLSelectElement
      let value: string
      if (_comp !== "") {
        value = _comp
      } else {
        value = selected_service.value
      }
      if (currentMenu == 1) {
        let query = gql`${CHAINCODE_PACKAGES_QUERY(value)}`
        return await client.query(
          { query: query,fetchPolicy: 'no-cache' }
        ).then((
          result: any
        ) => {
          resolve(setPackages(result.data.List_chaincodes_peer.response))
        })
          .catch(err => {
            setMessage("Error retrieving the packages for chaincode " + err)
            error(err)
          })
      } else {
        let query = gql`${BLOCK_PACKAGES_QUERY(value)}`
        await client.query(
          { query: query,fetchPolicy: 'no-cache' }
        ).then((
          result: any
        ) => {
          console.log(result)
          resolve(setPackages(result.data.List_blocks_orderer.response))
        })
          .catch(err => {
            setMessage("Error retrieving the packages for blocks" + err)
            error(err)
          })
      }
    })
  }
  const fetchComponents = async (_filter: string) => {
    let query = gql`${COMPONENTS_QUERY}`
    await client.query(
      {
        query: query
      }
    ).then(async (result: any) => {
      let result_final: string[] = []
      for (let i = 0; i < result.data.List_components.services.length; i++) {
        let item: string = result.data.List_components.services[i] as string
        if (item.includes(_filter)) {
          result_final.push(item)
        }
      }
      setComponents(result_final)
      if (result_final.length != 0) {
        await fetchPackages(result_final[0])
      }
    })
      .catch((error: any) => {
        setMessage("Some error occured when getting components: " + error)
      })
  }
  useEffect(() => {
    if (currentMenu != 0) {
      fetchComponents(currentMenu == 1 ? "peer" : "orderer")
    }
  }, [currentMenu])
  return (
    <div className='container_beauty w-full h-screen flex flex-row justify-center items-center relative'>
      <div id="loading" className='z-30 hidden w-full h-full absolute opacity-85 blur-xl bg-black' />
      <div id="loading2" className='z-50 hidden absolute inset-x-auto inset-y-1/4'>
        <div className="loader">
          <span className="loader-text">loading</span>
          <span className="load"></span>
        </div>
      </div>
      <MenuChannelName fetchPackages={fetchComponents} file={file} setMessage={setMessage} />
      <div className="card basis-11/12 h-5/6">
        <div className="card__content w-full h-full flex flex-col">
          <div className='w-full h-2/5 flex flex-row'>
            <div className='m-6 w-3/6 flex flex-row justify-between'>
              <h1 className='text-white font-bold text-4xl mt-6'>Admin Manager Prototype Page</h1>
              <Btc />
            </div>
            <div className='w-3/6 flex flex-row justify-around mt-12'>
              <div onClick={() => { createDelayFunc(5, () => setMenu(1)) }} className='w-full'>
                <button>
                  <span className="text p-10 pl-20 pr-20">Peer</span>
                </button>
              </div>
              <div onClick={() => { createDelayFunc(5, () => setMenu(2)) }} className='w-full'>
                <button>
                  <span className="text p-10 pl-20 pr-20">Orderer</span>
                </button>
              </div>
            </div>
          </div>
          {currentMenu == 0 ? (
            <div className='bg-white flex flex-row justify-center items-center w-full h-full rounded-lg'>
              <h1 className='text-4xl font-bold'>SELECT A COMPONENT</h1>
            </div>
          ) : (
            <div className='z-0 w-full h-5/6 flex flex-row'>
              <OptionsMenu file={file} setFile={setFile} setMessage={setMessage} fetchPackages={fetchPackages} packages={packages} components={components} menu={currentMenu} setMenu={setMenu} />
              <div className='bg-white w-4/6  rounded-lg flex flex-col items-center'>
                <div className='mt-5'>
                  <h1 className='text text-4xl font-bold'>
                    Response
                  </h1>
                </div>
                <div className='overflow-y-auto  w-5/6 h-5/6'>
                  {message}
                </div>
              </div>
            </div>
          )}
        </div>
      </div>
    </div>
  )
}

export default App;
