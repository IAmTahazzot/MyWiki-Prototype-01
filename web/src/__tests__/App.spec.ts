import { describe, it, expect } from 'vite-plus/test'

import { createPinia } from 'pinia'
import { defineComponent } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'
import { mount } from '@vue/test-utils'
import App from '../App.vue'

describe('App', () => {
  it('renders the wiki shell and dashboard navigation', async () => {
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [{ path: '/', component: defineComponent({ template: '<div>Dashboard content</div>' }) }],
    })
    await router.push('/')

    const wrapper = mount(App, {
      global: { plugins: [createPinia(), router] },
    })
    await router.isReady()

    expect(wrapper.text()).toContain('morrow')
    expect(wrapper.text()).toContain('Dashboard')
    expect(wrapper.text()).toContain('Dashboard content')
  })
})
