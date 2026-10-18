import service from '@/utils/request'

export const sendTextMessage = (data) => {
  return service({
    url: '/feishu/sendTextMessage',
    method: 'post',
    data
  })
}
