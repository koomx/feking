import service from '@/utils/request'

export const listNews = (params) => {
  return service({ url: '/tenderNews/list', method: 'get', params })
}

export const newsStats = (params) => {
  return service({ url: '/tenderNews/stats', method: 'get', params })
}

export const getNews = (params) => {
  return service({ url: '/tenderNews/get', method: 'get', params })
}

export const createNews = (data) => {
  return service({ url: '/tenderNews', method: 'post', data })
}

export const updateNews = (data) => {
  return service({ url: '/tenderNews', method: 'put', data })
}

export const handleNews = (data) => {
  return service({ url: '/tenderNews/handle', method: 'put', data })
}

export const getNotify = () => {
  return service({ url: '/tenderNews/notify', method: 'get' })
}

export const saveNotify = (data) => {
  return service({ url: '/tenderNews/notify', method: 'put', data })
}

export const deleteNews = (params) => {
  return service({ url: '/tenderNews', method: 'delete', params })
}
