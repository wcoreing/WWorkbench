import { useEffect, useState } from 'react'
import { api } from '../../api/client'
import type { NoteSummary, NotebookGroup } from '../../api/types'
import { backdropDismissProps, ModalPortal, pressProps } from '../../components/compat'
import { NotebookSidebar } from '../notebook/NotebookSidebar'
import { notebookRootsFor, primaryNotebookRoot } from '../notebook/businessRoots'
import { useI18n } from '../../i18n'
import { notify } from '../../notify'

type Props = {
  open: boolean
  onClose: () => void
  onPick: (noteId: string) => void
}

/** HostNotePicker 用文档产品同一棵侧栏树选择要关联的笔记。 */
export function HostNotePicker({ open, onClose, onPick }: Props) {
  const { t } = useI18n()
  const roots = notebookRootsFor('notebook')
  const [groups, setGroups] = useState<NotebookGroup[]>([])
  const [summaries, setSummaries] = useState<NoteSummary[]>([])
  const [search, setSearch] = useState('')
  const [folderId, setFolderId] = useState(primaryNotebookRoot('notebook'))

  useEffect(() => {
    if (!open) return
    setSearch('')
    setFolderId(primaryNotebookRoot('notebook'))
    void Promise.all([api.listNotebookGroups(), api.listNotes()])
      .then(([groupList, noteList]) => {
        setGroups(groupList as NotebookGroup[])
        setSummaries(noteList as NoteSummary[])
      })
      .catch((e: Error) => notify.error(e.message))
  }, [open])

  if (!open) return null

  return (
    <ModalPortal>
      <div className="wn-modal-backdrop wn-modal-backdrop-top" {...backdropDismissProps(onClose)}>
        <div
          className="wn-modal wn-modal-compact host-note-picker"
          role="dialog"
          aria-labelledby="host-note-picker-title"
          onClick={(e) => e.stopPropagation()}
          onPointerDown={(e) => e.stopPropagation()}
        >
          <header className="wn-modal-header">
            <h2 id="host-note-picker-title" className="wn-modal-title">
              {t('terminal.hostNotePick')}
            </h2>
          </header>
          <div className="wn-modal-body host-note-picker-body">
            <NotebookSidebar
              pick
              scopeRootIds={roots}
              groups={groups}
              summaries={summaries}
              search={search}
              activeTabId={null}
              selectedFolderId={folderId}
              onSelectFolder={setFolderId}
              onSearchChange={setSearch}
              onOpenNote={onPick}
            />
          </div>
          <footer className="wn-modal-footer">
            <button type="button" className="wn-btn wn-btn-sm" {...pressProps(onClose)}>
              {t('common.cancel')}
            </button>
          </footer>
        </div>
      </div>
    </ModalPortal>
  )
}
