import { useState } from 'react'
import { ContextMenu } from '../../components/ContextMenu'
import { pressProps } from '../../components/compat'
import { useI18n } from '../../i18n'
import type { HostNoteLink } from './hostNotes'

type Props = {
  notes: HostNoteLink[]
  activeNoteId?: string
  onOpen: (noteId: string) => void
  onUnlink: (noteId: string) => void
}

/** HostNoteBranch 挂在左侧主机行下面的已关联文档。关联与取消都在右键菜单。 */
export function HostNoteBranch({ notes, activeNoteId, onOpen, onUnlink }: Props) {
  const { t } = useI18n()
  const [menu, setMenu] = useState<{ x: number; y: number; noteId: string } | null>(null)
  if (notes.length === 0) return null
  return (
    <div className="host-note-branch">
      <ul className="host-note-list">
        {notes.map((note) => (
          <li key={note.noteId}>
            <button
              type="button"
              className={`host-note-link${activeNoteId === note.noteId ? ' is-active' : ''}`}
              title={note.noteId}
              {...pressProps(() => onOpen(note.noteId), { stop: true })}
              onContextMenu={(e) => {
                e.preventDefault()
                e.stopPropagation()
                setMenu({ x: e.clientX, y: e.clientY, noteId: note.noteId })
              }}
            >
              {note.title || note.noteId}
            </button>
          </li>
        ))}
      </ul>
      {menu ? (
        <ContextMenu x={menu.x} y={menu.y} onDismiss={() => setMenu(null)}>
          <button
            type="button"
            className="wn-context-item"
            {...pressProps(() => {
              const noteId = menu.noteId
              setMenu(null)
              onUnlink(noteId)
            })}
          >
            {t('terminal.hostNoteUnlink')}
          </button>
        </ContextMenu>
      ) : null}
    </div>
  )
}
