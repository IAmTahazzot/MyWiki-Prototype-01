import { describe, expect, it } from 'vite-plus/test'
import { categoryColor } from '@/utils/categoryColor'

describe('categoryColor', () => {
  it('returns a stable color for the same category name regardless of casing', () => {
    expect(categoryColor('Reading')).toEqual(categoryColor('reading'))
  })

  it('usually assigns different palette colors to different categories', () => {
    expect(categoryColor('Reading')).not.toEqual(categoryColor('Work'))
  })
})
