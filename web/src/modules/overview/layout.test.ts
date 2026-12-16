import { describe, expect, it } from 'vitest'
import { defaultLayout, moveWidget, parseLayout, resizeWidget, toggleWidget } from './layout'

describe('parseLayout', () => {
  it('uses the default layout when nothing is saved or the data is broken', () => {
    expect(parseLayout(null)).toEqual(defaultLayout())
    expect(parseLayout('not json')).toEqual(defaultLayout())
    expect(parseLayout('{"a":1}')).toEqual(defaultLayout())
  })

  it('keeps an empty layout (everything hidden on purpose)', () => {
    expect(parseLayout('[]')).toEqual([])
  })

  it('drops unknown and duplicated widgets and fixes bad sizes', () => {
    const raw = JSON.stringify([{ id: 'alerts', size: 'full' }, { id: 'nope' }, { id: 'alerts' }, { id: 'disks', size: 'huge' }, 3, null])
    expect(parseLayout(raw)).toEqual([{ id: 'alerts', size: 'full' }, { id: 'disks', size: 'half' }])
  })
})

describe('layout edits', () => {
  const base = [{ id: 'alerts', size: 'half' }, { id: 'todo', size: 'half' }] as const

  it('toggles a widget on (at the end, default size) and off', () => {
    const on = toggleWidget([...base], 'brief')
    expect(on.at(-1)).toEqual({ id: 'brief', size: 'full' })
    expect(toggleWidget(on, 'brief')).toEqual(base)
  })

  it('moves a widget and ignores moves past the edges', () => {
    expect(moveWidget([...base], 'todo', -1).map((w) => w.id)).toEqual(['todo', 'alerts'])
    expect(moveWidget([...base], 'alerts', -1)).toEqual(base)
    expect(moveWidget([...base], 'todo', 1)).toEqual(base)
  })

  it('resizes one widget only', () => {
    expect(resizeWidget([...base], 'todo', 'full')).toEqual([{ id: 'alerts', size: 'half' }, { id: 'todo', size: 'full' }])
  })
})
