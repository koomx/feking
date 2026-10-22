import service from '@/utils/request'

export const crawlerRedis = () => {
  return service({
    url: '/crawler/redis',
    method: 'get'
  })
}

export const crawlerConfig = () => {
  return service({
    url: '/crawler/config',
    method: 'get'
  })
}

export const crawlerDefault = () => {
  return service({
    url: '/crawler/config/default',
    method: 'get'
  })
}

export const saveCrawlerConfig = (data) => {
  return service({
    url: '/crawler/config',
    method: 'put',
    data
  })
}

export const crawlerSiteSources = () => {
  return service({
    url: '/crawler/site/source',
    method: 'get'
  })
}

export const crawlerSites = (params) => {
  return service({
    url: '/crawler/site',
    method: 'get',
    params
  })
}

export const importCrawlerSites = (data) => {
  return service({
    url: '/crawler/site/import',
    method: 'post',
    data
  })
}

export const listCategory = () => {
  return service({
    url: '/crawler/category',
    method: 'get'
  })
}

export const createCategory = (data) => {
  return service({
    url: '/crawler/category',
    method: 'post',
    data
  })
}

export const updateCategory = (data) => {
  return service({
    url: '/crawler/category',
    method: 'put',
    data
  })
}

export const deleteCategory = (data) => {
  return service({
    url: '/crawler/category',
    method: 'delete',
    data
  })
}

export const listPage = (params) => {
  return service({ url: '/crawler/page', method: 'get', params })
}

export const getPage = (params) => {
  return service({ url: '/crawler/page/detail', method: 'get', params })
}

export const processPage = (data) => {
  return service({ url: '/crawler/page/process', method: 'put', data })
}

export const deletePage = (data) => {
  return service({ url: '/crawler/page', method: 'delete', data })
}

export const pageStat = () => {
  return service({ url: '/crawler/page/stat', method: 'get' })
}

export const savePage = (data) => {
  return service({ url: '/crawler/page', method: 'post', data })
}

export const listPageSites = () => {
  return service({ url: '/crawler/page/site', method: 'get' })
}

export const listLabel = () => {
  return service({ url: '/crawler/label', method: 'get' })
}

export const createLabel = (data) => {
  return service({ url: '/crawler/label', method: 'post', data })
}

export const updateLabel = (data) => {
  return service({ url: '/crawler/label', method: 'put', data })
}

export const deleteLabel = (data) => {
  return service({ url: '/crawler/label', method: 'delete', data })
}

export const listTag = () => {
  return service({
    url: '/crawler/tag',
    method: 'get'
  })
}

export const createTag = (data) => {
  return service({
    url: '/crawler/tag',
    method: 'post',
    data
  })
}

export const updateTag = (data) => {
  return service({
    url: '/crawler/tag',
    method: 'put',
    data
  })
}

export const listAtlas = (params) => {
  return service({ url: '/crawler/atlas', method: 'get', params })
}

export const saveAtlas = (data) => {
  return service({ url: data.ID ? '/crawler/atlas' : '/crawler/atlas', method: data.ID ? 'put' : 'post', data })
}

export const deleteAtlas = (data) => {
  return service({ url: '/crawler/atlas', method: 'delete', data })
}

export const listMap = (params) => {
  return service({ url: '/crawler/map', method: 'get', params })
}

export const saveMap = (data) => {
  return service({ url: '/crawler/map', method: data.ID ? 'put' : 'post', data })
}

export const deleteMap = (data) => {
  return service({ url: '/crawler/map', method: 'delete', data })
}

export const deleteTag = (data) => {
  return service({
    url: '/crawler/tag',
    method: 'delete',
    data
  })
}

export const nodeConfig = (params) => {
  return service({ url: '/crawler/node-config', method: 'get', params })
}

export const saveNodeConfig = (data) => {
  return service({ url: '/crawler/node-config', method: 'put', data })
}

export const deleteNodeConfig = (data) => {
  return service({ url: '/crawler/node-config', method: 'delete', data })
}

export const runtimeComponents = () => service({ url: '/crawler/runtime', method: 'get' })

export const runtimeNodes = (params) => service({ url: '/crawler/runtime/node', method: 'get', params })

export const runtimeNode = (params) => service({ url: '/crawler/runtime/node/detail', method: 'get', params })

export const saveCrawlerSite = (data) => {
  return service({
    url: '/crawler/site',
    method: 'put',
    data
  })
}
