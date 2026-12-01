import { useCallback, useEffect, useState } from 'react'
import { api } from '../../api/client'
import { notify } from '../../notify'

export type HostNoteLink = {
  hostId: string
  noteId: string
  title: string
  sortOrder?: number
}

/** useHostNoteLinks 主机与文档的关联。关联不改文档自己的主机字段。 */
export function useHostNoteLinks() {
  const [links, setLinks] = useState<HostNoteLink[]>([])

  const refresh = useCallback(async () => {
    try {
      setLinks(await api.listHostNoteLinks())
    } catch (e) {
      notify.error((e as Error).message)
    }
  }, [])

  useEffect(() => {
    void refresh()
  }, [refresh])

  const forHost = useCallback(
    (hostId: string) => links.filter((row) => row.hostId === hostId),
    [links],
  )

  const link = useCallback(
    async (hostId: string, noteId: string) => {
      await api.linkHostNote(hostId, noteId)
      await refresh()
    },
    [refresh],
  )

  const unlink = useCallback(
    async (hostId: string, noteId: string) => {
      await api.unlinkHostNote(hostId, noteId)
      await refresh()
    },
    [refresh],
  )

  return { links, forHost, link, unlink, refresh }
}
