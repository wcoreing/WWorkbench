import { Suspense, useEffect, useMemo, useState } from 'react'
import { api } from '../api/client'
import { useAppStore } from '../stores/appStore'
import { bootstrapAppState } from '../stores/bootstrapApp'
import { listRegisteredProductIds, resolveProductViews } from '../plugin/registry'
import { useMountedProductViews } from './useMountedProductViews'
import { useParkHiddenProductCompositor } from './parkHiddenProductCompositor'
import { ProductRail } from './ProductRail'
import { ShellChrome } from './ShellChrome'
import { StatusBar } from './StatusBar'
import { AgentPanel } from '../features/agent/AgentPanel'
import {
  subscribeAgentUiActions,
  subscribeCursorJobConsume,
  subscribeMcpConfirm,
  subscribeMcpEpisodeClose,
  subscribeMcpSkillOffer,
  subscribeMcpStage,
} from '../features/agent/agentUiActions'
import { startWorkbenchRadar } from '../workbench/workbenchRadar'
import { useAgentStore } from '../stores/agentStore'
import { ConfirmHost } from '../components/ConfirmHost'
import { NotifyHost } from '../notify'
import { installFocusGate } from '../components/compat'
import { installInAppLinkGuard } from '../utils/inAppLinks'
import { ResourceDialogHost } from '../workbench/resourceWindow'
import { useI18n } from '../i18n'
import type { ProductId } from './products'
import './shell.css'

/** 多产品线工作台壳 */
export function AppShell() {
  const { activeProduct, preferencesReady } = useAppStore()
  const { t } = useI18n()
  const [booting, setBooting] = useState(!preferencesReady)
  const agentOpen = useAgentStore((s) => s.panelOpen)
  const toggleAgent = useAgentStore((s) => s.togglePanel)
  const { mountedProducts } = useMountedProductViews(activeProduct)
  const productViews = useMemo(() => resolveProductViews(), [])
  const productKeys = useMemo(() => listRegisteredProductIds(), [])
  useParkHiddenProductCompositor(activeProduct)

  useEffect(() => {
    if (preferencesReady) {
      setBooting(false)
      return
    }
    void bootstrapAppState()
      .catch((err) => {
        console.error(err)
        useAppStore.getState().setStatusMessage(
          err instanceof Error ? err.message : String(err),
        )
      })
      .finally(() => setBooting(false))
  }, [preferencesReady])

  useEffect(() => {
    api.getVersion().then(useAppStore.getState().setVersion).catch((err) => {
      console.error(err)
    })
  }, [])

  useEffect(() => subscribeAgentUiActions(), [])
  useEffect(() => subscribeCursorJobConsume(), [])
  useEffect(() => subscribeMcpConfirm(), [])
  useEffect(() => subscribeMcpStage(), [])
  useEffect(() => subscribeMcpSkillOffer(), [])
  useEffect(() => subscribeMcpEpisodeClose(), [])
  useEffect(() => startWorkbenchRadar(), [])
  useEffect(() => installFocusGate(), [])
  useEffect(() => installInAppLinkGuard(), [])

  if (booting) {
    return (
      <div className="workbench-shell">
        <div className="pane-empty">{t('shell.booting')}</div>
      </div>
    )
  }

  return (
    <div className={`workbench-shell${activeProduct === 'terminal' ? ' is-terminal-glass' : ''}`}>
      <ShellChrome agentOpen={agentOpen} onToggleAgent={toggleAgent} />
      <div className={`workbench-body${agentOpen ? ' agent-open' : ''}`}>
        <ProductRail />
        <div className="workbench-content">
          {productKeys.map((key: ProductId) => {
            if (!mountedProducts.has(key)) return null
            const View = productViews[key]
            const visible = activeProduct === key
            return (
              <div
                key={key}
                className={`product-view-host${visible ? ' is-active' : ''}`}
                hidden={!visible}
                aria-hidden={!visible}
              >
                <Suspense fallback={<div className="pane-empty">{t('shell.loadingProduct')}</div>}>
                  <View />
                </Suspense>
              </div>
            )
          })}
        </div>
        <AgentPanel collapsed={!agentOpen} />
      </div>
      <StatusBar />
      <div id="wwb-overlay-root" className="workbench-overlay-root" />
      <ConfirmHost />
      <NotifyHost />
      <ResourceDialogHost />
    </div>
  )
}
