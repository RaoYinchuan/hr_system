import request from '@/utils/request'

export function getYuqueDoc(url: string) {
  return request.post('/yuque/doc', { url })
}

export function batchGetYuqueDocs(urls: string[]) {
  return request.post('/yuque/docs/batch', { urls })
}

export function getYuqueToc(namespace: string) {
  return request.get('/yuque/toc', { params: { namespace } })
}

