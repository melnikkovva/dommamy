import { downloadFile, getList, post, put, send } from './client'
import type { HelpItem, HelpRequest } from '../types'

export const getHelp = () => getList<HelpItem>('/api/help')
export const giveHelp = (mother_id: number, kind: string, sum: number, check_file?: File) => {
  if (!check_file) return post<HelpItem>('/api/help', { mother_id, kind, sum })
  const form = new FormData()
  form.append('mother_id', String(mother_id))
  form.append('kind', kind)
  form.append('sum', String(sum))
  form.append('file', check_file)
  return send<HelpItem>('POST', '/api/help', form)
}
export const downloadCheck = (url: string) => downloadFile(url)
export const getRequests = (status = '') => getList<HelpRequest>('/api/requests?status=' + encodeURIComponent(status))
export const getMotherRequests = (motherId: number) => getList<HelpRequest>('/api/mother/' + motherId + '/requests')
export const createRequest = (mother_id: number, kind: string, description: string, situation: string) =>
  post<HelpRequest>('/api/requests', { mother_id, kind, description, situation })
export const setRequestStatus = (id: number, status: string, comment: string) =>
  put<HelpRequest>('/api/requests/' + id + '/status', { status, comment })
export const issueRequest = (id: number, help_id: number) =>
  post<HelpRequest>('/api/requests/' + id + '/issue', { help_id })
