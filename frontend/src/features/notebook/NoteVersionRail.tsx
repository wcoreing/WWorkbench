import { useCallback, useEffect, useState } from 'react'
import { api } from '../../api/client'
import { pressProps } from '../../components/compat'
import { useI18n } from '../../i18n'
import { notify } from '../../notify'
import { askConfirm } from '../../utils/askConfirm'
import { basenameRel } from './notebookPathOps'

type VersionItem = { hash: string; short: string; subject: string; when: string }
type FileDiff = { path: string; add: number; del: number; lines?: { kind: string; text: string }[] }

type Props = {
  noteId: string
  onRestored?: () => void
  onDiff: (diff: FileDiff | null, empty: boolean) => void
}

function subjectLabel(subject: string): string {
  const s = (subject || '').trim()
  if (!s) return '—'
  if (s.startsWith('update_skill:')) return s.slice('update_skill:'.length).trim() || s
  if (s.startsWith('写前检查点')) return s
  if (s.startsWith('restore:')) return `↩ ${s.slice('restore:'.length).trim() || s}`
  return s
}

/** NoteVersionRail 弹窗内的版本栏。点一行只看本件相对当前正文的 diff。 */
export function NoteVersionRail({ noteId, onRestored, onDiff }: Props) {
  const { t } = useI18n()
  const [repo, setRepo] = useState('')
  const [versions, setVersions] = useState<VersionItem[]>([])
  const [enabled, setEnabled] = useState(false)
  const [head, setHead] = useState('')
  const [busy, setBusy] = useState(false)
  const [picked, setPicked] = useState('')

  const refresh = useCallback(async () => {
    if (!noteId) return
    setBusy(true)
    try {
      const st = await api.listNoteVersions(noteId, 40)
      setRepo((st.repo || '').trim())
      setEnabled(Boolean(st.enabled))
      setVersions(Array.isArray(st.versions) ? st.versions : [])
      setHead((st.head || '').trim())
    } catch (e) {
      notify.error((e as Error).message)
      setVersions([])
      setEnabled(false)
      setRepo('')
    } finally {
      setBusy(false)
    }
  }, [noteId])

  useEffect(() => {
    setPicked('')
    onDiff(null, false)
    void refresh()
  }, [noteId, refresh, onDiff])

  const showDiff = async (hash: string) => {
    setPicked(hash)
    setBusy(true)
    try {
      const res = await api.diffNoteFile(noteId, hash)
      onDiff(res.fileDiff || null, Boolean(res.empty || !res.fileDiff))
    } catch (e) {
      notify.error((e as Error).message)
    } finally {
      setBusy(false)
    }
  }

  const createVersion = async () => {
    if (!repo) return
    setBusy(true)
    try {
      await api.pinDirVersion(repo, t('notebook.dirVersionCreateMessage'))
      await refresh()
      onRestored?.()
    } catch (e) {
      notify.error((e as Error).message)
    } finally {
      setBusy(false)
    }
  }

  const restore = async (v: VersionItem) => {
    if (!repo) return
    const ok = await askConfirm({
      title: t('notebook.dirVersionRestoreTitle'),
      message: t('notebook.dirVersionRestoreMsg', {
        short: v.short || v.hash.slice(0, 7),
        subject: subjectLabel(v.subject),
      }),
      confirmLabel: t('notebook.dirVersionRestore'),
      danger: true,
    })
    if (!ok) return
    setBusy(true)
    try {
      await api.restoreDirVersion(repo, v.hash, t('notebook.dirVersionRestoreIntent', { short: v.short || v.hash.slice(0, 7) }))
      await refresh()
      onRestored?.()
    } catch (e) {
      notify.error((e as Error).message)
    } finally {
      setBusy(false)
    }
  }

  return (
    <aside className="notebook-version-rail" aria-label={t('notebook.dirVersions')}>
      <header className="notebook-version-rail-head">
        <strong>{t('notebook.dirVersions')}</strong>
        <span title={noteId}>{basenameRel(noteId) || noteId}</span>
        {repo ? <span title={repo}>{basenameRel(repo)}</span> : null}
      </header>
      <div className="notebook-version-rail-actions">
        {enabled ? (
          <button type="button" className="wn-btn wn-btn-xs wn-btn-primary" disabled={busy || !repo} {...pressProps(() => void createVersion())}>
            {t('notebook.dirVersionCreate')}
          </button>
        ) : repo ? (
          <button
            type="button"
            className="wn-btn wn-btn-xs wn-btn-primary"
            disabled={busy}
            {...pressProps(() => {
              void api.enableDirVersion(repo).then(() => refresh()).catch((e: Error) => notify.error(e.message))
            })}
          >
            {t('notebook.dirVersionEnable')}
          </button>
        ) : null}
      </div>
      {!enabled ? <p className="notebook-version-rail-empty">{t('notebook.dirVersionsDisabled')}</p> : null}
      {enabled && versions.length === 0 ? <p className="notebook-version-rail-empty">{t('notebook.dirVersionsEmpty')}</p> : null}
      <ul>
        {versions.map((v) => {
          const current = head && (v.hash === head || head.startsWith(v.hash) || v.hash.startsWith(head))
          return (
            <li key={v.hash} className={picked === v.hash ? 'is-picked' : ''}>
              <button type="button" className="notebook-version-rail-row" {...pressProps(() => void showDiff(v.hash))}>
                <span className="notebook-version-rail-short">{v.short || v.hash.slice(0, 7)}</span>
                {current ? <span className="notebook-version-rail-badge">{t('notebook.dirVersionHead')}</span> : null}
                <span className="notebook-version-rail-subject">{subjectLabel(v.subject)}</span>
              </button>
              {!current ? (
                <button type="button" className="notebook-version-rail-restore" title={t('notebook.dirVersionRestore')} {...pressProps(() => void restore(v))}>
                  {t('notebook.dirVersionRestore')}
                </button>
              ) : null}
            </li>
          )
        })}
      </ul>
    </aside>
  )
}

/** NoteVersionView 文件的版本视图：版本栏与本件 diff，不与编辑区同时出现。 */
export function NoteVersionView({ noteId, onRestored }: { noteId: string; onRestored?: () => void }) {
  const { t } = useI18n()
  const [diff, setDiff] = useState<FileDiff | null>(null)
  const [empty, setEmpty] = useState(false)
  const onDiff = useCallback((next: FileDiff | null, isEmpty: boolean) => {
    setDiff(next)
    setEmpty(isEmpty)
  }, [])
  return (
    <div className="notebook-version-view">
      <NoteVersionRail noteId={noteId} onDiff={onDiff} onRestored={onRestored} />
      <div className="notebook-version-stage">
        {diff || empty ? (
          <NoteFileDiff diff={diff} empty={empty} />
        ) : (
          <p className="notebook-version-rail-empty">{t('notebook.fileDiffPick')}</p>
        )}
      </div>
    </div>
  )
}

/** NoteFileDiff 本件的行级对照。 */
export function NoteFileDiff({ diff, empty }: { diff: FileDiff | null; empty: boolean }) {
  const { t } = useI18n()
  if (!diff && !empty) return null
  return (
    <div className="notebook-file-diff">
      <div className="notebook-file-diff-head">
        <span>{diff?.path ? diff.path.split('/').pop() : t('notebook.fileDiffOf')}</span>
        {diff?.del ? <span className="agent-diff-stat agent-diff-del">-{diff.del}</span> : null}
        {diff?.add ? <span className="agent-diff-stat agent-diff-add">+{diff.add}</span> : null}
        {empty ? <span className="notebook-file-diff-empty">{t('notebook.fileDiffEmpty')}</span> : null}
      </div>
      {diff?.lines?.length ? (
        <div className="agent-diff-panel">
          {diff.lines.map((ln, i) => (
            <div key={i} className={`agent-diff-line agent-diff-${ln.kind || 'eq'}`}>
              {ln.text || ' '}
            </div>
          ))}
        </div>
      ) : null}
    </div>
  )
}
