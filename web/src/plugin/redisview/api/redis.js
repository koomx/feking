import service from '@/utils/request'

export const redisInfo = () => {
  return service({
    url: '/redisview/info',
    method: 'get'
  })
}

export const redisKeys = (params) => {
  return service({
    url: '/redisview/key',
    method: 'get',
    params
  })
}

export const redisValue = (params) => {
  return service({
    url: '/redisview/value',
    method: 'get',
    params
  })
}

export const redisCommand = (data) => {
  return service({
    url: '/redisview/command',
    method: 'post',
    data
  })
}
