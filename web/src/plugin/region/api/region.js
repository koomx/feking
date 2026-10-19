import service from '@/utils/request'

export const listRegion = (params) => {
  return service({
    url: '/region/list',
    method: 'get',
    params
  })
}

export const listChildren = (params) => {
  return service({
    url: '/region/children',
    method: 'get',
    params
  })
}

export const getRegion = (params) => {
  return service({
    url: '/region/get',
    method: 'get',
    params
  })
}
