import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import router from './router'

export function mountResearchWorkspace(documentRoot: Document): void {
  const host = documentRoot.querySelector<HTMLElement>('#app')
  if (!host) {
    throw new Error('research workspace host is missing')
  }

  const application = createApp(App)
  application.config.errorHandler = (error, _instance, detail) => {
    const event = new CustomEvent('research-workspace-error', {
      detail: { error, lifecycle: detail },
    })
    host.dispatchEvent(event)
    console.error('research workspace failed', error)
  }
  application.use(createPinia())
  application.use(router)
  application.mount(host)
}
