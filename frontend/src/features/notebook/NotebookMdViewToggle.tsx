import { pressProps } from '../../components/compat'
import { useI18n } from '../../i18n'

export type NotebookMdViewMode = 'page' | 'source' | 'split' | 'preview' | 'versions'

const MODES: NotebookMdViewMode[] = ['source', 'split', 'preview']

type Props = {
  mode: NotebookMdViewMode
  onChange: (mode: NotebookMdViewMode) => void
  showPage?: boolean
  /** 非 Markdown 文件只有编辑与版本。 */
  showMarkdown?: boolean
  onGenerate?: () => void
  generating?: boolean
}

/** NotebookMdViewToggle 文件视图分段。版本是文件基础视图，与编辑、双屏、预览互斥。 */
export function NotebookMdViewToggle({ mode, onChange, showPage, showMarkdown = true, onGenerate, generating }: Props) {
  const { t } = useI18n()
  const base: NotebookMdViewMode[] = showMarkdown ? [...MODES] : ['source']
  const modes: NotebookMdViewMode[] = showPage && showMarkdown ? ['page', ...base] : base
  modes.push('versions')

  const labels: Record<NotebookMdViewMode, string> = {
    page: t('notebook.derivedOpen'),
    source: t('notebook.viewSource'),
    split: t('notebook.viewSplit'),
    preview: t('notebook.viewPreviewOnly'),
    versions: t('notebook.dirVersions'),
  }

  return (
    <div className="notebook-view-seg">
      {onGenerate ? (
        <button
          type="button"
          className="notebook-view-seg-btn notebook-view-seg-generate"
          disabled={generating}
          title={t('notebook.generatePageHint')}
          {...pressProps(() => onGenerate(), { disabled: Boolean(generating) })}
        >
          {generating ? t('notebook.generatingPage') : t('notebook.generatePage')}
        </button>
      ) : null}
      <div className="notebook-view-seg-modes" role="radiogroup" aria-label={t('notebook.viewMode')}>
        {modes.map((m) => (
          <button
            key={m}
            type="button"
            role="radio"
            aria-checked={mode === m}
            className={`notebook-view-seg-btn${mode === m ? ' is-active' : ''}`}
            title={labels[m]}
            {...pressProps(() => onChange(m))}
          >
            {labels[m]}
          </button>
        ))}
      </div>
    </div>
  )
}
