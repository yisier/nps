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

export const Card = box(
  'Card',
  'flex flex-col gap-5 rounded-xl border bg-card py-5 text-card-foreground shadow-sm'
)
export const CardHeader = box(
  'CardHeader',
  'grid auto-rows-min grid-rows-[auto_auto] items-start gap-1 px-5 has-data-[slot=card-action]:grid-cols-[1fr_auto]'
)
export const CardTitle = box('CardTitle', 'text-sm leading-none font-semibold', 'h3')
export const CardDescription = box('CardDescription', 'text-xs text-muted-foreground', 'p')
export const CardAction = box('CardAction', 'col-start-2 row-span-2 row-start-1 self-start justify-self-end')
export const CardContent = box('CardContent', 'px-5')
export const CardFooter = box('CardFooter', 'flex items-center px-5')
