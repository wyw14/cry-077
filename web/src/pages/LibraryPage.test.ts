import { beforeEach, describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import LibraryPage from './LibraryPage.vue'

describe('LibraryPage', () => {
  beforeEach(() => setActivePinia(createPinia()))

  it('filters local material by script and query', async () => {
    const wrapper = mount(LibraryPage, { global: { plugins: [createPinia()] } })
    await wrapper.get('select').setValue('金文')
    expect(wrapper.findAll('tbody tr')).toHaveLength(1)
    expect(wrapper.text()).toContain('铭图 0321')
    await wrapper.get('input').setValue('不存在的出处')
    expect(wrapper.findAll('tbody tr')).toHaveLength(0)
  })

  it('toggles favorite without selecting another row', async () => {
    const wrapper = mount(LibraryPage, { global: { plugins: [createPinia()] } })
    const favorite = wrapper.findAll('button[title="切换收藏"]')[1]
    expect(favorite.classes()).not.toContain('active')
    await favorite.trigger('click')
    expect(favorite.classes()).toContain('active')
  })
})
