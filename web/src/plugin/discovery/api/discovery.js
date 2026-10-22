import service from '@/utils/request'

export const discoveryReady = () => service({ url: '/discovery/ready', method: 'get' })

export const listApps = () => service({ url: '/discovery/app', method: 'get' })

export const queryApps = (params) => service({ url: '/discovery/query', method: 'get', params })

export const registerApp = (data) => service({ url: '/discovery/app', method: 'post', data })

export const setApp = (data) => service({ url: '/discovery/app', method: 'put', data })

export const deleteApp = (data) => service({ url: '/discovery/app', method: 'delete', data })

export const listEnvs = () => service({ url: '/discovery/env', method: 'get' })

export const createEnv = (data) => service({ url: '/discovery/env', method: 'post', data })

export const deleteEnv = (data) => service({ url: '/discovery/env', method: 'delete', data })

export const listRegions = () => service({ url: '/discovery/region', method: 'get' })

export const createRegion = (data) => service({ url: '/discovery/region', method: 'post', data })

export const deleteRegion = (data) => service({ url: '/discovery/region', method: 'delete', data })

export const listNodes = (params) => service({ url: '/discovery/instance', method: 'get', params })

export const listSimulators = (params) => service({ url: '/discovery/simulator', method: 'get', params })

export const startSimulators = (data) => service({ url: '/discovery/simulator', method: 'post', data })

export const stopSimulator = (data) => service({ url: '/discovery/simulator', method: 'delete', data })
