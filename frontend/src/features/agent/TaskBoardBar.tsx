import { useCallback, useEffect, useState } from 'react'
import { api } from '../../api/client'
import { pressProps } from '../../components/compat'
import { useI18n } from '../../i18n'

interface TaskBoardItem {
  id: string
  intent?: string
  lane: string
  laneLabel: string
  reason?: string
  watchdog?: string
  mandate?: string
  pendingCount?: number
  outputAt?: number
}

/** TaskBoardBar 任务板：执行中、等待回答、等待审查、受阻。继续只恢复执行，不扩大授权。 */
export function TaskBoardBar() {
  const { t } = useI18n()
  const [open, setOpen] = useState(false)
  const [items, setItems] = useState<TaskBoardItem[]>([])
  const [error, setError] = useState('')

  const load = useCallback(async () => {
    try {
      const next = (await api.listTaskBoard()) as TaskBoardItem[]
      setItems(Array.isArray(next) ? next : [])
      setError('')
    } catch (e) {
      setError((e as Error).message)
    }
  }, [])

  useEffect(() => {
    void load()
  }, [load])

  const waiting = items.filter((item) => item.lane === 'answer' || item.lane === 'blocked' || item.lane === 'review').length

  const ack = async (id: string) => {
    setError('')
    try {
      await api.ackTaskLane(id)
      await load()
    } catch (e) {
      setError((e as Error).message)
    }
  }

  return (
    <div className="agent-context-bill">
      <button
        type="button"
        className={`agent-panel-text-btn${open ? ' is-active' : ''}`}
        {...pressProps(() => {
          setOpen((v) => !v)
          void load()
        })}
      >
        {t('agent.taskBoard')}
        {waiting > 0 ? ` ${waiting}` : ''}
      </button>
      {open && (
        <div className="agent-context-bill-panel">
          {items.length === 0 && <p className="agent-context-bill-empty">{t('agent.taskBoardEmpty')}</p>}
          <ul>
            {items.map((item) => (
              <li key={item.id} className={`task-lane task-lane-${item.lane || 'running'}`}>
                <span>
                  <strong>{item.laneLabel}</strong> {item.intent}
                  {item.reason ? ` · ${item.reason}` : ''}
                  {item.watchdog && item.watchdog !== item.reason ? ` · ${item.watchdog}` : ''}
                  {item.mandate ? ` · ${item.mandate}` : ''}
                  {item.outputAt ? ` · ${t('agent.taskBoardOutput')}` : ''}
                </span>
                {(item.lane === 'answer' || item.lane === 'blocked') && (
                  <button type="button" {...pressProps(() => void ack(item.id))}>
                    {t('agent.taskBoardContinue')}
                  </button>
                )}
              </li>
            ))}
          </ul>
          {error && <p className="agent-context-bill-error">{error}</p>}
        </div>
      )}
    </div>
  )
}
