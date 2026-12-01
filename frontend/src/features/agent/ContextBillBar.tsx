import { useCallback, useEffect, useState } from 'react'
import { api } from '../../api/client'
import { pressProps } from '../../components/compat'
import { useI18n } from '../../i18n'

interface BillItem {
  id: string
  text: string
}

interface ContextBill {
  projectId?: string
  focus?: string
  pins?: BillItem[]
  asides?: BillItem[]
}

/** ContextBillBar 舞台上的上下文账单：钉约束进下一轮前馈，旁问不进模型。 */
export function ContextBillBar() {
  const { t } = useI18n()
  const [open, setOpen] = useState(false)
  const [text, setText] = useState('')
  const [bill, setBill] = useState<ContextBill | null>(null)
  const [error, setError] = useState('')

  const load = useCallback(async () => {
    try {
      const next = (await api.getContextBill()) as ContextBill
      setBill(next)
      setError('')
    } catch (e) {
      setError((e as Error).message)
    }
  }, [])

  useEffect(() => {
    void load()
  }, [load])

  const run = async (action: string, body = text, id = '') => {
    setError('')
    try {
      const next = (await api.mutateContextBill(action, body, id)) as ContextBill
      setBill(next)
      if (action !== 'unpin' && action !== 'clear_focus') {
        setText('')
      }
    } catch (e) {
      setError((e as Error).message)
    }
  }

  const pins = bill?.pins ?? []
  const asides = bill?.asides ?? []
  const n = pins.length + (bill?.focus ? 1 : 0)

  return (
    <div className="agent-context-bill">
      <button
        type="button"
        className={`agent-panel-text-btn${open ? ' is-active' : ''}`}
        {...pressProps(() => setOpen((v) => !v))}
      >
        {t('agent.contextBill')}
        {n > 0 ? ` ${n}` : ''}
      </button>
      {open && (
        <div className="agent-context-bill-panel">
          {!bill?.projectId && <p className="agent-context-bill-empty">{t('agent.contextBillNoProject')}</p>}
          {bill?.focus && (
            <p className="agent-context-bill-focus">
              {bill.focus}
              <button type="button" {...pressProps(() => void run('clear_focus', '', ''))}>
                {t('agent.contextBillClear')}
              </button>
            </p>
          )}
          {pins.length === 0 && asides.length === 0 && !bill?.focus && (
            <p className="agent-context-bill-empty">{t('agent.contextBillEmpty')}</p>
          )}
          <ul>
            {pins.map((item) => (
              <li key={item.id}>
                <span>{item.text}</span>
                <button type="button" {...pressProps(() => void run('unpin', '', item.id))}>
                  ×
                </button>
              </li>
            ))}
            {asides.map((item) => (
              <li key={item.id} className="is-aside">
                <span>{item.text}</span>
                <button type="button" {...pressProps(() => void run('unpin', '', item.id))}>
                  ×
                </button>
              </li>
            ))}
          </ul>
          <div className="agent-context-bill-form">
            <input
              value={text}
              placeholder={t('agent.contextBillPlaceholder')}
              onChange={(e) => setText(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === 'Enter') {
                  e.preventDefault()
                  void run('pin')
                }
              }}
            />
            <button type="button" {...pressProps(() => void run('pin'))}>
              {t('agent.contextBillPin')}
            </button>
            <button type="button" {...pressProps(() => void run('aside'))}>
              {t('agent.contextBillAside')}
            </button>
            <button type="button" {...pressProps(() => void run('set_focus'))}>
              {t('agent.contextBillFocus')}
            </button>
          </div>
          {error && <p className="agent-context-bill-error">{error}</p>}
        </div>
      )}
    </div>
  )
}
