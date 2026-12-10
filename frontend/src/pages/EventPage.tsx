import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { getMothers } from '../api/mothers'
import { getEvents, getParticipants, registerMother, updateParticipant } from '../api/events'
import { errorText } from '../api/client'
import { useLoad } from '../hooks/useLoad'
import LoadState from '../components/LoadState'
import { useToast } from '../components/Toast'
import { fmtDateTime, fullName } from '../utils/format'
import type { Mother, Participant } from '../types'

const callStatuses = [
  { value: 'not_called', label: 'Не звонили' },
  { value: 'coming', label: 'Придёт' },
  { value: 'not_coming', label: 'Не придёт' },
  { value: 'no_answer', label: 'Нет ответа' },
  { value: 'not_recorded', label: 'Нет данных' },
]

function Contact({ mother }: { mother: Mother }) {
  return mother.phone
    ? <a href={'tel:' + mother.phone}>{mother.phone}</a>
    : <Link to={'/mothers/' + mother.id}>Открыть карточку</Link>
}

function CallNote({ initialValue, onSave }: { initialValue: string; onSave: (note: string) => Promise<void> }) {
  const [note, setNote] = useState(initialValue)
  const [saving, setSaving] = useState(false)

  async function save() {
    setSaving(true)
    try {
      await onSave(note)
    } catch {
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="event-note-editor">
      <input aria-label="Заметка к звонку" value={note} onChange={(e) => setNote(e.target.value)} placeholder="Добавить заметку" maxLength={500} />
      {note !== initialValue && <button className="event-link-button" onClick={save} disabled={saving}>{saving ? 'Сохраняю…' : 'Сохранить'}</button>}
    </div>
  )
}

export default function EventPage() {
  const id = Number(useParams().id)
  const toast = useToast()
  const [isAdding, setIsAdding] = useState(false)
  const [addingMothers, setAddingMothers] = useState(false)
  const [selectedMothers, setSelectedMothers] = useState<number[]>([])
  const [addSearch, setAddSearch] = useState('')
  const [search, setSearch] = useState('')
  const [callFilter, setCallFilter] = useState('all')
  const [savingMother, setSavingMother] = useState<number | null>(null)
  const [now, setNow] = useState(() => Date.now())
  const { data, error, reload } = useLoad(async () => {
    const [events, mothers, participants] = await Promise.all([getEvents(), getMothers(), getParticipants(id)])
    return { event: events.find((event) => event.id === id) || null, mothers, participants }
  }, [id])

  useEffect(() => {
    const timer = window.setInterval(() => setNow(Date.now()), 30_000)
    return () => window.clearInterval(timer)
  }, [])

  if (!data) return <LoadState error={error} />
  const event = data.event
  if (!event) return <div className="card">Такого мероприятия нет. <Link to="/events">К списку</Link></div>

  const startsAt = new Date(event.starts_at)
  const endsAt = new Date(event.ends_at)
  const currentTime = new Date(now)
  const beforeEvent = currentTime < startsAt
  const afterEvent = currentTime >= endsAt
  const duringEvent = !beforeEvent && !afterEvent
  const mothersById = new Map(data.mothers.map((mother) => [mother.id, mother]))
  const participantIds = new Set(data.participants.map((participant) => participant.mother_id))
  const availableMothers = data.mothers
    .filter((mother) => !participantIds.has(mother.id))
    .filter((mother) => `${fullName(mother)} ${mother.phone}`.toLowerCase().includes(addSearch.toLowerCase()))
  const filteredParticipants = data.participants.filter((participant) => {
    const mother = mothersById.get(participant.mother_id)
    const matchesSearch = `${mother ? fullName(mother) : ''} ${mother?.phone || ''}`.toLowerCase().includes(search.toLowerCase())
    const matchesStatus = afterEvent || callFilter === 'all' || participant.call_status === callFilter
    return matchesSearch && matchesStatus
  })
  const callCounts = data.participants.reduce<Record<string, number>>((counts, participant) => {
    counts[participant.call_status] = (counts[participant.call_status] || 0) + 1
    return counts
  }, {})
  const attendanceCounts = data.participants.reduce<Record<string, number>>((counts, participant) => {
    counts[participant.attendance_status] = (counts[participant.attendance_status] || 0) + 1
    return counts
  }, {})

  async function addSelectedMothers() {
    setAddingMothers(true)
    try {
      const results = await Promise.all(selectedMothers.map((motherId) =>
        registerMother(id, motherId).then(() => null).catch((err) => errorText(err)),
      ))
      const added = results.filter((result) => result === null).length
      const failures = results.filter((result): result is string => result !== null)
      if (added > 0) toast(`Добавлено в список: ${added}`)
      if (failures.length > 0) toast(failures[0], true)
      setSelectedMothers([])
      setIsAdding(false)
      reload()
    } finally {
      setAddingMothers(false)
    }
  }

  async function saveCallStatus(motherId: number, status: string, callNote?: string) {
    setSavingMother(motherId)
    try {
      await updateParticipant(id, motherId, { call_status: status, ...(callNote === undefined ? {} : { call_note: callNote }) })
      reload()
    } catch (err) {
      toast(errorText(err), true)
    } finally {
      setSavingMother(null)
    }
  }

  async function saveAttendance(motherId: number, status: string) {
    setSavingMother(motherId)
    try {
      await updateParticipant(id, motherId, { attendance_status: status })
      reload()
    } catch (err) {
      toast(errorText(err), true)
    } finally {
      setSavingMother(null)
    }
  }

  const phaseLabel = beforeEvent ? 'До мероприятия' : duringEvent ? 'Мероприятие идёт' : 'Мероприятие завершено'

  return (
    <div className="event-workspace">
      <div className="page-head event-page-head">
        <div>
          <h1>{event.title}</h1>
          <p className="muted"><Link to="/events">Мероприятия</Link> / Карточка</p>
        </div>
        <span className={'event-state ' + (afterEvent ? 'is-finished' : '')}>{phaseLabel}</span>
      </div>

      <section className="card event-summary">
        <div className="event-summary-item"><span>Тип мероприятия</span><strong>{event.type_name || '—'}</strong></div>
        <div className="event-summary-item"><span>Дата и время</span><strong>{fmtDateTime(event.starts_at)}–{new Date(event.ends_at).toLocaleTimeString('ru-RU', { hour: '2-digit', minute: '2-digit' })}</strong></div>
        <div className="event-summary-item"><span>Место</span><strong>{event.place || 'Место не указано'}</strong></div>
        <div className="event-summary-item"><span>В списке</span><strong>{data.participants.length} мам{event.max_people ? ` · подтвердили: ${callCounts.coming || 0} из ${event.max_people}` : ''}</strong></div>
      </section>

      <div className="event-phases" aria-label="Этапы работы с мероприятием">
        <div className={'event-phase ' + (beforeEvent ? 'is-current' : 'is-done')}>
          <strong>1. Список и обзвон</strong>
        </div>
        <div className={'event-phase ' + (afterEvent ? 'is-current' : 'is-locked')}>
          <strong>2. Фактическое посещение</strong>
          <span>{afterEvent ? '' : `Будет доступно после ${fmtDateTime(event.ends_at)}`}</span>
        </div>
      </div>

      {!afterEvent ? (
        <section className="card event-roster-card">
          <div className="event-section-heading">
            <div>
              <h2>Список обзвона · {data.participants.length} мам</h2>
              <p>{duringEvent ? 'Мероприятие уже началось. Список обзвона доступен только для просмотра.' : ''}</p>
            </div>
            {beforeEvent && <button className="btn" onClick={() => setIsAdding((open) => !open)}>{isAdding ? 'Закрыть' : '+ Добавить мам'}</button>}
          </div>

          {isAdding && beforeEvent && (
            <div className="event-add-panel">
              <label className="event-search-label">
                <span>Найдите мам по имени или телефону</span>
              </label>
              <div className="event-mother-picker">
                {availableMothers.map((mother) => (
                  <label className="event-mother-option" key={mother.id}>
                    <input type="checkbox" checked={selectedMothers.includes(mother.id)} onChange={(e) => setSelectedMothers((current) => e.target.checked ? [...current, mother.id] : current.filter((value) => value !== mother.id))} />
                    <span><strong>{fullName(mother)}</strong><small>{mother.phone || 'Телефон не указан'}</small></span>
                  </label>
                ))}
                {availableMothers.length === 0 && <p className="muted">Все найденные мамы уже в списке.</p>}
              </div>
              <div className="event-picker-footer">
                <span className="muted">Выбрано: {selectedMothers.length}</span>
                <button className="btn btn-primary" onClick={addSelectedMothers} disabled={selectedMothers.length === 0 || addingMothers}>{addingMothers ? 'Добавляем…' : 'Добавить в список'}</button>
              </div>
            </div>
          )}

          <div className="event-call-summary">
            {callStatuses.map((status) => (
              <button key={status.value} className={'event-count-chip ' + (callFilter === status.value ? 'is-selected' : '')} onClick={() => setCallFilter(callFilter === status.value ? 'all' : status.value)}>
                {status.label} · {callCounts[status.value] || 0}
              </button>
            ))}
          </div>
          <div className="event-filter-row">
            <input aria-label="Поиск участниц" value={search} onChange={(e) => setSearch(e.target.value)} placeholder="Поиск по имени или телефону" />
            {callFilter !== 'all' && <button className="event-link-button" onClick={() => setCallFilter('all')}>Сбросить фильтр</button>}
          </div>

          {duringEvent && <p className="event-stage-notice">Обзвон завершён. Фактическую явку можно будет отметить после окончания мероприятия.</p>}
          <div className="table-wrap">
            <table className="event-table">
              <thead><tr><th>Мама</th><th>Контакт</th><th>Ответ на приглашение</th><th>Заметка к звонку</th></tr></thead>
              <tbody>
                {filteredParticipants.map((participant) => {
                  const mother = mothersById.get(participant.mother_id)
                  if (!mother) return null
                  return (
                    <tr key={participant.mother_id}>
                      <td><Link to={'/mothers/' + mother.id}><strong>{fullName(mother)}</strong></Link></td>
                      <td><Contact mother={mother} /></td>
                      <td>
                        {beforeEvent ? (
                          <select aria-label={'Ответ на приглашение: ' + fullName(mother)} value={participant.call_status} disabled={savingMother === mother.id} onChange={(e) => saveCallStatus(mother.id, e.target.value)}>
                            {callStatuses.map((status) => <option key={status.value} value={status.value} disabled={status.value === 'not_recorded'}>{status.label}</option>)}
                          </select>
                        ) : <span className="event-status-pill">{callStatuses.find((status) => status.value === participant.call_status)?.label || 'Нет данных'}</span>}
                      </td>
                      <td>{beforeEvent ? <CallNote key={participant.call_note} initialValue={participant.call_note} onSave={(note) => saveCallStatus(mother.id, participant.call_status, note)} /> : participant.call_note || '—'}</td>
                    </tr>
                  )
                })}
                {filteredParticipants.length === 0 && <tr><td colSpan={4} className="muted">{data.participants.length === 0 ? 'Добавьте мам в список обзвона.' : 'По этому запросу ничего не найдено.'}</td></tr>}
              </tbody>
            </table>
          </div>
        </section>
      ) : (
        <section className="card event-roster-card">
          <div className="event-section-heading">
            <div>
              <h2>Фактическое посещение · {data.participants.length} мам</h2>
              <p>Отметьте, кто пришёл. Ответы на звонки сохранены отдельно и не меняются.</p>
            </div>
          </div>
          <div className="event-attendance-summary">
            <span className="event-count-chip is-coming">Пришли · {attendanceCounts.came || 0}</span>
            <span className="event-count-chip">Не пришли · {attendanceCounts.absent || 0}</span>
            <span className="event-count-chip">Не отмечено · {attendanceCounts.pending || 0}</span>
          </div>
          <div className="event-filter-row">
            <input aria-label="Поиск участниц" value={search} onChange={(e) => setSearch(e.target.value)} placeholder="Поиск по имени или телефону" />
          </div>
          <div className="table-wrap">
            <table className="event-table">
              <thead><tr><th>Мама</th><th>Контакт</th><th>Ответ при обзвоне</th><th>Фактическая явка</th></tr></thead>
              <tbody>
                {filteredParticipants.map((participant: Participant) => {
                  const mother = mothersById.get(participant.mother_id)
                  if (!mother) return null
                  return (
                    <tr key={participant.mother_id}>
                      <td><Link to={'/mothers/' + mother.id}><strong>{fullName(mother)}</strong></Link></td>
                      <td><Contact mother={mother} /></td>
                      <td><span className="event-status-pill">{callStatuses.find((status) => status.value === participant.call_status)?.label || 'Нет данных'}</span></td>
                      <td>
                        <select aria-label={'Фактическая явка: ' + fullName(mother)} disabled={savingMother === mother.id} value={participant.attendance_status} onChange={(e) => saveAttendance(mother.id, e.target.value)}>
                          <option value="pending">Не отмечено</option>
                          <option value="came">Пришла</option>
                          <option value="absent">Не пришла</option>
                        </select>
                      </td>
                    </tr>
                  )
                })}
                {filteredParticipants.length === 0 && <tr><td colSpan={4} className="muted">{data.participants.length === 0 ? 'Список обзвона пуст.' : 'По этому запросу ничего не найдено.'}</td></tr>}
              </tbody>
            </table>
          </div>
        </section>
      )}
    </div>
  )
}
