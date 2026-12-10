import { useState } from 'react'
import { addIprNote, addIprTask, createIprBlock, getIpr, setIprTaskCompleted, updateIprBlock } from '../../api/ipr'
import LoadState from '../../components/LoadState'
import { useToast } from '../../components/Toast'
import { useLoad } from '../../hooks/useLoad'
import { errorText } from '../../api/client'
import { fmtDate, fmtDateTime } from '../../utils/format'
import type { IprBlock, IprNote, IprTask, IprTaskInput } from '../../types'

type TaskDraft = { title: string; due_date: string }

function blocksWord(count: number) {
  const lastTwo = count % 100
  const last = count % 10
  if (lastTwo >= 11 && lastTwo <= 14) return 'блоков'
  if (last === 1) return 'блок'
  if (last >= 2 && last <= 4) return 'блока'
  return 'блоков'
}

function NoteItem({ note, blockTitle }: { note: IprNote; blockTitle?: string }) {
  return (
    <article className="ipr-note-item">
      <p>{note.text}</p>
      <div className="ipr-note-meta">
        <span>{note.author || 'Сотрудник'}</span>
        <time dateTime={note.created_at}>{fmtDateTime(note.created_at)}</time>
      </div>
      {blockTitle && <span className="ipr-note-context">{blockTitle}</span>}
    </article>
  )
}

function BlockCard({
  motherId,
  block,
  notes,
  onSaved,
  onError,
}: {
  motherId: number
  block: IprBlock
  notes: IprNote[]
  onSaved: (message: string) => void
  onError: (message: string) => void
}) {
  const [editing, setEditing] = useState(false)
  const [title, setTitle] = useState(block.title)
  const [goal, setGoal] = useState(block.goal)
  const [taskForm, setTaskForm] = useState(false)
  const [taskTitle, setTaskTitle] = useState('')
  const [taskDueDate, setTaskDueDate] = useState('')
  const [noteForm, setNoteForm] = useState(false)
  const [noteText, setNoteText] = useState('')
  const [busy, setBusy] = useState(false)
  const done = block.tasks.filter((task) => task.completed).length
  const isComplete = block.tasks.length > 0 && done === block.tasks.length

  const save = async (action: () => Promise<unknown>, message: string) => {
    setBusy(true)
    try {
      await action()
      onSaved(message)
      return true
    } catch (error) {
      onError(errorText(error))
      return false
    } finally {
      setBusy(false)
    }
  }

  const saveBlock = async (event: { preventDefault: () => void }) => {
    event.preventDefault()
    if (await save(() => updateIprBlock(motherId, block.id, { title, goal }), 'Изменения блока сохранены')) setEditing(false)
  }

  const saveTask = async (event: { preventDefault: () => void }) => {
    event.preventDefault()
    const task: IprTaskInput = { title: taskTitle.trim(), ...(taskDueDate ? { due_date: taskDueDate } : {}) }
    if (await save(() => addIprTask(motherId, block.id, task), 'Задача добавлена')) {
      setTaskTitle('')
      setTaskDueDate('')
      setTaskForm(false)
    }
  }

  const saveNote = async (event: { preventDefault: () => void }) => {
    event.preventDefault()
    if (await save(() => addIprNote(motherId, noteText, block.id), 'Заметка добавлена')) {
      setNoteText('')
      setNoteForm(false)
    }
  }

  const toggleTask = (task: IprTask) => {
    void save(() => setIprTaskCompleted(motherId, task.id, !task.completed), task.completed ? 'Задача возвращена в работу' : 'Задача отмечена выполненной')
  }

  return (
    <article className="ipr-block-card">
      <div className="ipr-block-heading">
        {editing ? (
          <form className="ipr-edit-form" onSubmit={saveBlock}>
            <label className="ipr-field-label">Название блока
              <input value={title} maxLength={200} required onChange={(event) => setTitle(event.target.value)} />
            </label>
            <label className="ipr-field-label">Цель блока
              <textarea value={goal} maxLength={2000} rows={3} onChange={(event) => setGoal(event.target.value)} />
            </label>
            <div className="ipr-form-actions">
              <button className="btn btn-primary btn-small" type="submit" disabled={busy}>Сохранить</button>
              <button className="btn btn-small" type="button" onClick={() => setEditing(false)}>Отмена</button>
            </div>
          </form>
        ) : (
          <>
            <div className="ipr-block-title-line">
              <h3>{block.title}</h3>
              <span className={`ipr-status ${isComplete ? 'is-complete' : ''}`}>{isComplete ? 'Выполнен' : 'В работе'}</span>
            </div>
            {block.goal && <p className="ipr-block-goal">{block.goal}</p>}
          </>
        )}
      </div>

      <div className="ipr-task-list" aria-label="Задачи блока">
        {block.tasks.map((task) => (
          <label key={task.id} className={`ipr-task-row ${task.completed ? 'is-done' : ''}`}>
            <input
              type="checkbox"
              checked={task.completed}
              disabled={busy}
              onChange={() => toggleTask(task)}
              aria-label={`Отметить задачу выполненной: ${task.title}`}
            />
            <span className="ipr-task-copy">
              <span>{task.title}</span>
              <small>{task.completed && task.completed_at
                ? `Выполнено ${fmtDate(task.completed_at)}`
                : task.due_date ? `До ${fmtDate(task.due_date)}` : 'Срок не указан'}</small>
            </span>
          </label>
        ))}
      </div>

      {notes.length > 0 && (
        <div className="ipr-block-notes">
          {notes.map((note) => <NoteItem key={note.id} note={note} />)}
        </div>
      )}

      {taskForm && (
        <form className="ipr-inline-form" onSubmit={saveTask}>
          <label className="ipr-field-label">Новая задача
            <input value={taskTitle} maxLength={300} required autoFocus placeholder="Например, записаться к врачу" onChange={(event) => setTaskTitle(event.target.value)} />
          </label>
          <label className="ipr-field-label">Срок выполнения
            <input type="date" value={taskDueDate} onChange={(event) => setTaskDueDate(event.target.value)} />
          </label>
          <div className="ipr-form-actions">
            <button className="btn btn-primary btn-small" type="submit" disabled={busy}>Добавить задачу</button>
            <button className="btn btn-small" type="button" onClick={() => setTaskForm(false)}>Отмена</button>
          </div>
        </form>
      )}

      {noteForm && (
        <form className="ipr-inline-form" onSubmit={saveNote}>
          <label className="ipr-field-label">Заметка к блоку
            <textarea value={noteText} maxLength={5000} rows={3} required autoFocus placeholder="Запишите договорённости или наблюдения" onChange={(event) => setNoteText(event.target.value)} />
          </label>
          <div className="ipr-form-actions">
            <button className="btn btn-primary btn-small" type="submit" disabled={busy}>Сохранить заметку</button>
            <button className="btn btn-small" type="button" onClick={() => setNoteForm(false)}>Отмена</button>
          </div>
        </form>
      )}

      <div className="ipr-block-actions">
        {!editing && <button type="button" className="ipr-text-button" onClick={() => { setTitle(block.title); setGoal(block.goal); setEditing(true) }}>Изменить блок</button>}
        {!taskForm && <button type="button" className="ipr-text-button" onClick={() => setTaskForm(true)}>+ Добавить задачу</button>}
        {!noteForm && <button type="button" className="ipr-text-button" onClick={() => setNoteForm(true)}>Добавить заметку</button>}
        <span className="ipr-task-count">{done} из {block.tasks.length} задач</span>
      </div>
    </article>
  )
}

export default function IprTab({ motherId }: { motherId: number }) {
  const { data, error, reload } = useLoad(() => getIpr(motherId), [motherId])
  const toast = useToast()
  const [showCreate, setShowCreate] = useState(true)
  const [title, setTitle] = useState('')
  const [goal, setGoal] = useState('')
  const [tasks, setTasks] = useState<TaskDraft[]>([{ title: '', due_date: '' }])
  const [generalNote, setGeneralNote] = useState('')
  const [busy, setBusy] = useState(false)

  if (!data) return <LoadState error={error} />

  const blocks = data.blocks || []
  const notes = data.notes || []
  const allTasks = blocks.flatMap((block) => block.tasks || [])
  const completeTasks = allTasks.filter((task) => task.completed).length
  const progress = allTasks.length ? Math.round((completeTasks / allTasks.length) * 100) : 0

  const saveBlock = async (event: { preventDefault: () => void }) => {
    event.preventDefault()
    const taskInputs = tasks
      .filter((task) => task.title.trim())
      .map((task) => ({ title: task.title.trim(), ...(task.due_date ? { due_date: task.due_date } : {}) }))
    if (taskInputs.length === 0) {
      toast('Добавьте хотя бы одну задачу', true)
      return
    }
    setBusy(true)
    try {
      await createIprBlock(motherId, { title: title.trim(), goal: goal.trim(), tasks: taskInputs })
      setTitle('')
      setGoal('')
      setTasks([{ title: '', due_date: '' }])
      toast('Блок добавлен в план')
      reload()
    } catch (saveError) {
      toast(errorText(saveError), true)
    } finally {
      setBusy(false)
    }
  }

  const saveGeneralNote = async (event: { preventDefault: () => void }) => {
    event.preventDefault()
    setBusy(true)
    try {
      await addIprNote(motherId, generalNote)
      setGeneralNote('')
      toast('Заметка сохранена')
      reload()
    } catch (saveError) {
      toast(errorText(saveError), true)
    } finally {
      setBusy(false)
    }
  }

  const handleSaved = (message: string) => {
    toast(message)
    reload()
  }

  const blockTitles = new Map(blocks.map((block) => [block.id, block.title]))

  return (
    <div className="ipr-workspace">
      <header className="ipr-page-header">
        <div>
          <h2>Индивидуальный план развития</h2>
        </div>
        <button className="btn btn-primary" type="button" onClick={() => setShowCreate((value) => !value)}>
          {showCreate ? 'Скрыть форму' : '+ Новый блок'}
        </button>
      </header>

      <section className="ipr-overview" aria-label="Общий прогресс плана">
        <div className="ipr-overview-copy">
          <strong>Выполнено {completeTasks} из {allTasks.length} задач</strong>
          <span>{blocks.length} {blocksWord(blocks.length)} · {progress}% плана</span>
        </div>
        <div className="ipr-progress-track" role="progressbar" aria-valuenow={progress} aria-valuemin={0} aria-valuemax={100} aria-label="Прогресс ИПР">
          <div className="ipr-progress-fill" style={{ width: `${progress}%` }} />
        </div>
      </section>

      <div className="ipr-columns">
        <section className="ipr-block-column" aria-label="Блоки плана">
          {blocks.length ? blocks.map((block) => (
            <BlockCard
              key={block.id}
              motherId={motherId}
              block={block}
              notes={notes.filter((note) => note.block_id === block.id)}
              onSaved={handleSaved}
              onError={(message) => toast(message, true)}
            />
          )) : (
            <div className="ipr-empty-state">
              <span className="ipr-empty-mark" aria-hidden="true">＋</span>
              <h3>План пока пуст</h3>
              {!showCreate && <button className="btn btn-primary" type="button" onClick={() => setShowCreate(true)}>Создать первый блок</button>}
            </div>
          )}
        </section>

        <aside className="ipr-side-column">
          {showCreate && (
            <section className="ipr-side-card" id="ipr-create">
              <h3>Новый блок</h3>
              <form onSubmit={saveBlock}>
                <label className="ipr-field-label">Название блока *
                  <input value={title} maxLength={200} required placeholder="Например, здоровье семьи" onChange={(event) => setTitle(event.target.value)} />
                </label>
                <label className="ipr-field-label">Цель блока
                  <textarea value={goal} maxLength={2000} rows={3} placeholder="Какого результата хочется достичь?" onChange={(event) => setGoal(event.target.value)} />
                </label>
                <div className="ipr-task-draft-heading">
                  <strong>Задачи *</strong>
                </div>
                {tasks.map((task, index) => (
                  <div className="ipr-draft-task" key={index}>
                    <label className="ipr-field-label">Задача {index + 1}{index === 0}
                      <input
                        value={task.title}
                        maxLength={300}
                        required={index === 0}
                        placeholder="Например, записаться к врачу"
                        onChange={(event) => setTasks((items) => items.map((item, taskIndex) => taskIndex === index ? { ...item, title: event.target.value } : item))}
                      />
                    </label>
                    <label className="ipr-field-label">Срок выполнения
                      <input type="date" value={task.due_date} onChange={(event) => setTasks((items) => items.map((item, taskIndex) => taskIndex === index ? { ...item, due_date: event.target.value } : item))} />
                    </label>
                    {index > 0 && <button type="button" className="ipr-remove-draft" onClick={() => setTasks((items) => items.filter((_, taskIndex) => taskIndex !== index))}>Убрать задачу</button>}
                  </div>
                ))}
                <button className="ipr-text-button ipr-add-draft" type="button" disabled={tasks.length >= 50} onClick={() => setTasks((items) => [...items, { title: '', due_date: '' }])}>+ Добавить ещё задачу</button>
                <button className="btn btn-primary ipr-submit" type="submit" disabled={busy}>Создать блок</button>
              </form>
            </section>
          )}

          <section className="ipr-side-card ipr-notes-card">
            <h3>Заметки к плану</h3>
            {(
              <div className="ipr-note-list">
                {notes.slice(0, 8).map((note) => <NoteItem key={note.id} note={note} blockTitle={note.block_id ? blockTitles.get(note.block_id) : undefined} />)}
              </div>
            )}
            <form className="ipr-general-note-form" onSubmit={saveGeneralNote}>
              <label className="ipr-field-label">Новая заметка
                <textarea value={generalNote} maxLength={5000} rows={3} required placeholder="Добавьте договорённости или наблюдения" onChange={(event) => setGeneralNote(event.target.value)} />
              </label>
              <button className="btn ipr-note-submit" type="submit" disabled={busy}>Сохранить заметку</button>
            </form>
          </section>
        </aside>
      </div>
    </div>
  )
}