import service from '@/utils/request'

export const listSender = () => service({ url: '/email/sender', method: 'get' })
export const createSender = (data) => service({ url: '/email/sender', method: 'post', data })
export const updateSender = (data) => service({ url: '/email/sender', method: 'put', data })
export const deleteSender = (data) => service({ url: '/email/sender', method: 'delete', data })

export const listReceiver = () => service({ url: '/email/receiver', method: 'get' })
export const createReceiver = (data) => service({ url: '/email/receiver', method: 'post', data })
export const updateReceiver = (data) => service({ url: '/email/receiver', method: 'put', data })
export const deleteReceiver = (data) => service({ url: '/email/receiver', method: 'delete', data })

export const sendByAuth = (data) => service({ url: '/email/sendByAuth', method: 'post', data })
