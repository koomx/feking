import service from '@/utils/request'

export const sendTextMessage = (data) => {
  return service({
    url: '/notify/sendTextMessage',
    method: 'post',
    data
  })
}
