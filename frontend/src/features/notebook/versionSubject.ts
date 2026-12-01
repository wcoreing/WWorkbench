/** versionSubjectLabel 目录版本提交说明的展示名。版本栏与版本弹窗共用。 */
export function versionSubjectLabel(subject: string): string {
  const s = (subject || '').trim()
  if (!s) return '—'
  if (s.startsWith('update_skill:')) return s.slice('update_skill:'.length).trim() || s
  if (s.startsWith('写前检查点')) return s
  if (s.startsWith('restore:')) return `↩ ${s.slice('restore:'.length).trim() || s}`
  if (s.startsWith('save_workflow:')) return s.slice('save_workflow:'.length).trim() || s
  if (s === 'create_version' || s === 'ui_pin' || s === 'ui_create_version') return '手动创建'
  if (s.startsWith('create_version')) return s.slice('create_version'.length).replace(/^[:：]\s*/, '') || '手动创建'
  if (s.startsWith('ui_pin')) return s.slice('ui_pin'.length).replace(/^[:：]\s*/, '') || '手动创建'
  if (s.startsWith('pin:')) return s.slice('pin:'.length).trim() || s
  return s
}
