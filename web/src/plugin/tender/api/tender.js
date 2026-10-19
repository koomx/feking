import service from '@/utils/request'

export const listTender = (params) => {
  return service({
    url: '/tenderSite/list',
    method: 'get',
    params
  })
}

export const tenderStats = (params) => {
  return service({
    url: '/tenderSite/stats',
    method: 'get',
    params
  })
}

export const listTenderByRegion = (params) => {
  return service({
    url: '/tenderSite/byRegion',
    method: 'get',
    params
  })
}

export const createTender = (data) => {
  return service({
    url: '/tenderSite',
    method: 'post',
    data
  })
}

export const updateTender = (data) => {
  return service({
    url: '/tenderSite',
    method: 'put',
    data
  })
}

export const deleteTender = (params) => {
  return service({
    url: '/tenderSite',
    method: 'delete',
    params
  })
}
