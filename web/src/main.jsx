import React, { useEffect, useState } from 'react'
import { createRoot } from 'react-dom/client'
import './style.css'

async function request(options) {
  const response = await fetch('/api/jobs', { signal: AbortSignal.timeout(6000), ...options })
  const data = await response.json()
  if (!response.ok) throw new Error(data.error)
  return data
}

function Job({ job }) {
  const done = job.status === 'done'
  const timestamp = done ? job.processed_at : job.created_at
  const date = new Date(timestamp)

  return (
    <li>
      <span className="id">#{job.id}</span>
      <div className="task">
        <p>{job.text}</p>
        {done && <strong><span aria-hidden="true">↳ </span>{job.result}</strong>}
      </div>
      <span className={done ? 'done' : 'pending'}>{done ? 'Готово' : 'В очереди'}</span>
      <time dateTime={timestamp} title={date.toLocaleString('ru-RU')}>
        {date.toLocaleTimeString('ru-RU')}
      </time>
    </li>
  )
}

function App() {
  const [jobs, setJobs] = useState(null)
  const [text, setText] = useState('')
  const [sending, setSending] = useState(false)
  const [sendError, setSendError] = useState('')
  const [offline, setOffline] = useState(false)
  const length = Array.from(text.trim()).length

  useEffect(() => {
    if (sending) return
    let active = true
    let timer
    async function refresh() {
      try {
        const data = await request()
        if (!active) return
        setJobs(data.jobs)
        setOffline(false)
      } catch {
        if (active) setOffline(true)
      } finally {
        if (active) timer = setTimeout(refresh, 2000)
      }
    }
    refresh()
    return () => {
      active = false
      clearTimeout(timer)
    }
  }, [sending])

  async function submit(event) {
    event.preventDefault()
    if (!length || length > 160 || sending) return
    setSending(true)
    setSendError('')
    try {
      const job = await request({
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ text: text.trim() }),
      })
      setJobs(previous => [job, ...(previous ?? [])].slice(0, 30))
      setText('')
    } catch {
      setSendError('Не удалось подтвердить отправку. Проверьте список задач перед повтором.')
    } finally {
      setSending(false)
    }
  }

  return (
    <main>
      <header>
        <h1><span className="mark" aria-hidden="true" />Очередь</h1>
        <span className={offline ? 'offline' : 'sync'} role="status">
          {offline ? 'Связь с API потеряна' : jobs ? 'Обновление каждые 2 с' : 'Подключение…'}
        </span>
      </header>
      <form onSubmit={submit}>
        <label htmlFor="text">Новая задача</label>
        <p id="help">Введите текст. Воркер переведёт его в верхний регистр.</p>
        <div className="controls">
          <div className="field">
            <input id="text" placeholder="Например, привет Kubernetes" autoComplete="off"
              aria-invalid={length > 160} aria-describedby="help count" value={text}
              onChange={event => setText(event.target.value)} readOnly={sending} />
            <small id="count">{length}/160</small>
          </div>
          <button disabled={!length || length > 160 || sending}>
            {sending ? 'Отправляем…' : <>В очередь <span aria-hidden="true">→</span></>}
          </button>
        </div>
        {sendError && <p role="alert">{sendError}</p>}
      </form>
      <h2>Последние задачи</h2>
      {offline && <p role="alert">Список не обновился. Повторяем запрос автоматически.</p>}
      {jobs?.length ? (
        <ol>{jobs.map(job => <Job job={job} key={job.id} />)}</ol>
      ) : !offline && (
        <p className="empty">{jobs ? 'Здесь появится первая задача' : 'Загружаем задачи…'}</p>
      )}
    </main>
  )
}

createRoot(document.getElementById('root')).render(<App />)
