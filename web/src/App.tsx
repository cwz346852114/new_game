import { useCallback, useEffect, useState, type FormEvent } from 'react'
import './App.css'

type GameState = {
  score: number
  clicks: number
  updatedAt: string
}

type ScoreEntry = {
  name: string
  score: number
  createdAt: string
}

type BackendStatus = 'checking' | 'online' | 'offline'

async function api<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(`/api${path}`, {
    ...init,
    headers: { 'Content-Type': 'application/json', ...init?.headers },
  })
  if (!response.ok) {
    throw new Error(`请求失败 (${response.status})`)
  }
  return (await response.json()) as T
}

function App() {
  const [state, setState] = useState<GameState | null>(null)
  const [scores, setScores] = useState<ScoreEntry[]>([])
  const [name, setName] = useState('')
  const [status, setStatus] = useState<BackendStatus>('checking')
  const [notice, setNotice] = useState('')
  const [busy, setBusy] = useState(false)

  const loadScores = useCallback(async () => {
    try {
      setScores(await api<ScoreEntry[]>('/scores?limit=5'))
    } catch {
      // 排行榜拉取失败不影响主流程
    }
  }, [])

  useEffect(() => {
    let mounted = true
    void (async () => {
      try {
        const [health, gameState] = await Promise.all([
          api<{ status: string }>('/health'),
          api<GameState>('/game/state'),
        ])
        if (!mounted) return
        setStatus(health.status === 'ok' ? 'online' : 'offline')
        setState(gameState)
        await loadScores()
      } catch {
        if (mounted) {
          setStatus('offline')
          setNotice('后端未连接：请先在 server/ 目录运行 go run ./cmd/server')
        }
      }
    })()
    return () => {
      mounted = false
    }
  }, [loadScores])

  async function handleClick() {
    if (busy) return
    setBusy(true)
    setNotice('')
    try {
      setState(await api<GameState>('/game/click', { method: 'POST' }))
    } catch (error) {
      setNotice(error instanceof Error ? error.message : '请求失败')
    } finally {
      setBusy(false)
    }
  }

  async function handleReset() {
    if (busy) return
    setBusy(true)
    setNotice('')
    try {
      setState(await api<GameState>('/game/reset', { method: 'POST' }))
    } catch (error) {
      setNotice(error instanceof Error ? error.message : '请求失败')
    } finally {
      setBusy(false)
    }
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!name.trim() || !state || state.score === 0) return
    setNotice('')
    try {
      await api<ScoreEntry>('/scores', {
        method: 'POST',
        body: JSON.stringify({ name: name.trim(), score: state.score }),
      })
      setName('')
      await loadScores()
    } catch (error) {
      setNotice(error instanceof Error ? error.message : '提交失败')
    }
  }

  const statusText =
    status === 'checking' ? '连接中' : status === 'online' ? '服务已连接' : '服务离线'

  return (
    <div className="app">
      <header className="topbar">
        <div className="brand">
          <span className="brand-mark">◆</span>
          <span>NEW GAME</span>
        </div>
        <span className={`status status--${status}`}>
          <span className="dot" />
          {statusText}
        </span>
      </header>

      <main>
        <section className="hero">
          <p className="eyebrow">点击游戏 · 示例原型</p>
          <h1>准备好开始了吗？</h1>
          <p className="subtitle">
            点击按钮积累分数，再把成绩提交到排行榜。把这里替换成你的游戏逻辑就能开工。
          </p>

          <div className="score-panel">
            <div className="score-label">当前分数</div>
            <div className="score-value">{state?.score ?? 0}</div>
            <div className="score-meta">已点击 {state?.clicks ?? 0} 次</div>
          </div>

          <div className="actions">
            <button
              className="primary"
              onClick={handleClick}
              disabled={busy || status !== 'online'}
            >
              点击得分 +1
            </button>
            <button
              className="ghost"
              onClick={handleReset}
              disabled={busy || status !== 'online'}
            >
              重置
            </button>
          </div>
          {notice && <p className="notice">{notice}</p>}
        </section>

        <section className="board">
          <div className="board-head">
            <h2>排行榜</h2>
            <span>TOP 5</span>
          </div>

          <form className="submit" onSubmit={handleSubmit}>
            <input
              value={name}
              onChange={(event) => setName(event.target.value)}
              placeholder="输入玩家名"
              maxLength={24}
              aria-label="玩家名"
            />
            <button type="submit" disabled={status !== 'online' || !state || state.score === 0}>
              提交成绩
            </button>
          </form>

          {scores.length === 0 ? (
            <p className="empty">还没有成绩，来当第一名吧。</p>
          ) : (
            <ol className="ranking">
              {scores.map((entry, index) => (
                <li key={`${entry.name}-${entry.createdAt}`}>
                  <span className="rank">{String(index + 1).padStart(2, '0')}</span>
                  <span className="player">{entry.name}</span>
                  <span className="points">{entry.score}</span>
                </li>
              ))}
            </ol>
          )}
        </section>
      </main>

      <footer>React + Vite 前端 · Go 后端 · 编辑 src/App.tsx 开始你的游戏</footer>
    </div>
  )
}

export default App
