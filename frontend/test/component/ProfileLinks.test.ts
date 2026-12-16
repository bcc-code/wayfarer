// @vitest-environment nuxt
import { describe, it, expect } from 'vitest'
import { mountSuspended } from '@nuxt/test-utils/runtime'
import ProfileLinks from '../../layers/user/app/components/profile/ProfileLinks.vue'

const links = [
  {
    id: 'PL1',
    title: 'Hebrews Companion',
    description: 'Les og lytt til Hebreerbrevet',
    url: 'https://companion.bcc.media/read/1/',
    image: {
      url: 'https://cdn.example.com/hebrews.png',
      width: 64,
      height: 64,
      blurhash: null,
    },
  },
  {
    id: 'PL2',
    title: 'BCC Media',
    description: null,
    url: 'https://bcc.media',
    image: null,
  },
]

describe('ProfileLinks', () => {
  it('renders a row per link', async () => {
    const wrapper = await mountSuspended(ProfileLinks, { props: { links } })

    expect(wrapper.text()).toContain('Hebrews Companion')
    expect(wrapper.text()).toContain('Les og lytt til Hebreerbrevet')
    expect(wrapper.text()).toContain('BCC Media')
  })

  it('opens every link in a new tab, with the opener detached', async () => {
    const wrapper = await mountSuspended(ProfileLinks, { props: { links } })

    const anchors = wrapper.findAll('a')
    expect(anchors).toHaveLength(2)
    expect(anchors[0]!.attributes('href')).toBe(
      'https://companion.bcc.media/read/1/',
    )
    for (const anchor of anchors) {
      expect(anchor.attributes('target')).toBe('_blank')
      expect(anchor.attributes('rel')).toContain('noopener')
    }
  })

  it('renders a thumbnail only for a link that has one', async () => {
    const wrapper = await mountSuspended(ProfileLinks, { props: { links } })

    const images = wrapper.findAll('img')
    expect(images).toHaveLength(1)
    expect(images[0]!.attributes('src')).toBe(
      'https://cdn.example.com/hebrews.png',
    )
  })

  // The divider rides the content column, so it lines up with the title
  // whether or not the row has an image beside it.
  it('separates rows after the first, never before it', async () => {
    const wrapper = await mountSuspended(ProfileLinks, { props: { links } })

    const dividers = wrapper.findAll('.border-t')
    expect(dividers).toHaveLength(1)
    expect(dividers[0]!.text()).toContain('BCC Media')
  })
})
