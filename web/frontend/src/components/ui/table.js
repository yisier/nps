import { defineComponent, h } from 'vue'
import { cn } from '@/lib/utils'

function box(name, defaultClass, tag = 'div') {
  return defineComponent({
    name,
    inheritAttrs: false,
    props: { class: { type: [String, Array, Object], default: undefined } },
    setup(props, { slots, attrs }) {
      return () => h(tag, { ...attrs, class: cn(defaultClass, props.class) }, slots.default?.())
    },
  })
}

export const Table = defineComponent({
  name: 'Table',
  inheritAttrs: false,
  props: { class: { type: [String, Array, Object], default: undefined } },
  setup(props, { slots, attrs }) {
    return () =>
      h('div', { class: 'relative w-full overflow-x-auto' }, [
        h(
          'table',
          {
            ...attrs,
            class: cn('w-full caption-bottom text-sm', props.class),
          },
          slots.default?.()
        ),
      ])
  },
})

export const TableHeader = box('TableHeader', '[&_tr]:border-b', 'thead')
export const TableBody = box('TableBody', '[&_tr:last-child]:border-0', 'tbody')
export const TableFooter = box('TableFooter', 'border-t bg-muted/50 font-medium', 'tfoot')
export const TableRow = box(
  'TableRow',
  'border-b transition-colors hover:bg-muted/40 data-[state=selected]:bg-muted',
  'tr'
)
export const TableHead = box(
  'TableHead',
  'h-10 px-3 text-left align-middle text-xs font-medium whitespace-nowrap text-muted-foreground',
  'th'
)
export const TableCell = box('TableCell', 'px-3 py-2.5 align-middle', 'td')
export const TableCaption = box('TableCaption', 'mt-4 text-sm text-muted-foreground', 'caption')
