import service from '@/utils/request'

export const getCrawlTask = () => {
  return service({
    url: '/crawl/task',
    method: 'get'
  })
}

export const saveCrawlTask = (data) => {
  return service({
    url: '/crawl/task',
    method: 'put',
    data
  })
}

export const runCrawl = () => {
  return service({
    url: '/crawl/run',
    method: 'post'
  })
}

export const listCrawlPage = (params) => {
  return service({
    url: '/crawl/page',
    method: 'get',
    params
  })
}
