import service from '@/utils/request'

export const listAuth = () => {
  return service({
    url: '/feishu/auth',
    method: 'get'
  })
}

export const createAuth = (data) => {
  return service({
    url: '/feishu/auth',
    method: 'post',
    data
  })
}

export const updateAuth = (data) => {
  return service({
    url: '/feishu/auth',
    method: 'put',
    data
  })
}

export const deleteAuth = (data) => {
  return service({
    url: '/feishu/auth',
    method: 'delete',
    data
  })
}

export const sendTextMessage = (data) => {
  return service({
    url: '/feishu/sendTextMessage',
    method: 'post',
    data
  })
}
