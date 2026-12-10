import { get, post, put } from './client'
import type { IprBlock, IprCreateBlock, IprNote, IprOverview, IprTask, IprTaskInput } from '../types'

const base = (motherId: number) => `/api/mother/${motherId}/ipr`

export const getIpr = (motherId: number) => get<IprOverview>(base(motherId))
export const createIprBlock = (motherId: number, data: IprCreateBlock) =>
  post<IprBlock>(`${base(motherId)}/blocks`, data)
export const updateIprBlock = (motherId: number, blockId: number, data: { title: string; goal: string }) =>
  put<IprBlock>(`${base(motherId)}/blocks/${blockId}`, data)
export const addIprTask = (motherId: number, blockId: number, data: IprTaskInput) =>
  post<IprTask>(`${base(motherId)}/blocks/${blockId}/tasks`, data)
export const setIprTaskCompleted = (motherId: number, taskId: number, completed: boolean) =>
  put<IprTask>(`${base(motherId)}/tasks/${taskId}`, { completed })
export const addIprNote = (motherId: number, text: string, blockId?: number) =>
  post<IprNote>(`${base(motherId)}/notes`, { text, ...(blockId ? { block_id: blockId } : {}) })